package appmetrics

import (
	"fmt"

	"git.aqq.me/go/app/event"
)

const errPref = "appmetrics"

var sender *Sender

func init() {
	event.Init.AddHandler(initSender)
	event.Reload.AddHandler(reloadSender)
	event.Stop.AddHandler(destroySender)
}

// GetSender returns StatsD sender instance.
func GetSender() *Sender {
	if sender == nil {
		panic(fmt.Errorf("%s must be initialized first", errPref))
	}

	return sender
}

func initSender() error {
	if sender != nil {
		return nil
	}

	var err error
	sender, err = newSender()

	if err != nil {
		return err
	}

	return nil
}

func reloadSender() error {
	var err error
	sender, err = newSender()

	if err != nil {
		return err
	}

	return nil
}

func destroySender() error {
	if sender != nil {
		sender.Close()
		sender = nil
	}

	return nil
}
