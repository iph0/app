package launcher

import (
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"git.aqq.me/go/app"
	"git.aqq.me/go/app/applog"
	"git.aqq.me/go/app/event"
	"go.uber.org/zap"
)

var lchr *launcher

type launcher struct {
	logger  *zap.Logger
	reload  chan os.Signal
	stop    chan os.Signal
	running bool
	mx      *sync.Mutex
}

func init() {
	lchr = &launcher{
		mx: &sync.Mutex{},
	}

	event.Init.AddHandler(
		func() error {
			lchr.logger = applog.GetLogger()
			return nil
		},
	)

	log.SetFlags(0)
}

// Run method launches an application
func Run(runApp func() error) {
	lchr.Run(runApp)
}

// Stop method stops an application
func Stop() {
	lchr.Stop()
}

func (l *launcher) Run(run func() error) {
	err := l.initApp()

	if err != nil {
		log.Fatal("Initialization failed: " + err.Error())
	}

	err = l.runApp(run)

	if err != nil {
		l.logger.Error("Start failed: " + err.Error())
		return
	}

	defer func() {
		l.stopApp()
	}()

	for {
		var sig os.Signal

		select {
		case sig = <-l.reload:
		case sig = <-l.stop:
		}

		l.logger.Info("Got signal: " + sig.String())

		switch sig {
		case syscall.SIGHUP:
			l.reloadApp()
		default:
			return
		}
	}
}

func (l *launcher) Stop() {
	l.mx.Lock()
	defer l.mx.Unlock()

	if !l.running {
		return
	}

	select {
	case l.stop <- syscall.SIGTERM:
	default:
	}
}

func (l *launcher) initApp() error {
	l.reload = make(chan os.Signal, 1)
	l.stop = make(chan os.Signal, 1)

	return app.Init()
}

func (l *launcher) runApp(run func() error) error {
	signal.Notify(l.reload, syscall.SIGHUP)
	signal.Notify(l.stop, syscall.SIGINT, syscall.SIGTERM)

	err := run()

	if err != nil {
		return err
	}

	l.setRunning(true)

	return nil
}

func (l *launcher) reloadApp() {
	err := app.Reload()
	l.logger = applog.GetLogger()

	if err != nil {
		l.logger.Error("Reload failed: " + err.Error())
		return
	}
}

func (l *launcher) stopApp() {
	l.setRunning(false)

	defer func() {
		signal.Stop(l.reload)
		close(l.reload)

		signal.Stop(l.stop)
		close(l.stop)
	}()

	err := app.Stop()

	if err != nil {
		l.logger.Error("Stopped with error: " + err.Error())
		return
	}
}

func (l *launcher) setRunning(v bool) {
	l.mx.Lock()
	defer l.mx.Unlock()

	l.running = v
}
