package appmetrics

import (
	"fmt"
	"strings"
	"time"

	"git.aqq.me/go/app/appconf"
	"github.com/smira/go-statsd"
)

const (
	configBranchName = "metrics"

	tagFormatInName   = "inname"
	tagFormatInfluxDB = "influxdb"
	tagFormatDatadog  = "datadog"

	tagSep = "."
)

var defaultConfig = map[string]interface{}{
	"metrics": map[string]interface{}{
		"host":              "localhost",
		"port":              8125,
		"tagFormat":         tagFormatInName,
		"maxPacketSize":     1432,
		"flushInterval":     300,
		"reconnectInterval": 0,
		"retryTimeout":      5000,
		"bufPoolCapacity":   20,
		"sendQueueCapacity": 10,
		"sendLoopCount":     1,
	},
}

// Sender sends metric values to the StatsD daemon.
type Sender struct {
	config      senderConfig
	statsd      *statsd.Client
	tags        []string
	tagReplacer *strings.Replacer
}

type senderConfig struct {
	Host              string
	Port              int
	MetricPrefix      string
	TagFormat         string
	MaxPacketSize     int
	FlushInterval     time.Duration
	ReconnectInterval time.Duration
	RetryTimeout      time.Duration
	BufPoolCapacity   int
	SendQueueCapacity int
	SendLoopCount     int
	MetricAliases     map[string]string
	MetricFilter      map[string]bool
	Disable           bool
}

func init() {
	appconf.Require(defaultConfig)
}

func newSender() (*Sender, error) {
	var config senderConfig
	configRaw := appconf.GetConfig()
	err := appconf.Decode(configRaw[configBranchName], &config)

	if err != nil {
		return nil, fmt.Errorf("%s: invalid configuration: %s", errPref, err)
	}

	config.FlushInterval *= time.Millisecond
	config.ReconnectInterval *= time.Millisecond
	config.RetryTimeout *= time.Millisecond

	var tagFormat *statsd.TagFormat

	if config.TagFormat == tagFormatInName ||
		config.TagFormat == tagFormatInfluxDB {
		tagFormat = statsd.TagFormatInfluxDB
	} else if config.TagFormat == tagFormatDatadog {
		tagFormat = statsd.TagFormatDatadog
	} else {
		return nil, fmt.Errorf("%s: unknown tag format: %s", errPref,
			config.TagFormat)
	}

	if config.Disable {
		return &Sender{
			config: config,
		}, nil
	}

	hostport := fmt.Sprintf("%s:%d", config.Host, config.Port)

	statsdCli := statsd.NewClient(hostport,
		statsd.MetricPrefix(config.MetricPrefix),
		statsd.TagStyle(tagFormat),
		statsd.MaxPacketSize(config.MaxPacketSize),
		statsd.FlushInterval(config.FlushInterval),
		statsd.ReconnectInterval(config.ReconnectInterval),
		statsd.RetryTimeout(config.RetryTimeout),
		statsd.BufPoolCapacity(config.BufPoolCapacity),
		statsd.SendQueueCapacity(config.SendQueueCapacity),
		statsd.SendLoopCount(config.SendLoopCount),
		statsd.ReportInterval(0),
	)

	return &Sender{
		config:      config,
		statsd:      statsdCli,
		tags:        make([]string, 0, 10),
		tagReplacer: strings.NewReplacer(tagSep, "_"),
	}, nil
}

// Incr method increments metric value by 1.
func (s *Sender) Incr(name string, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.Incr(name, 1, ptags...)
}

// Decr method decrements metric value by 1.
func (s *Sender) Decr(name string, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.Decr(name, 1, ptags...)
}

// IncrBy method increments metric value by n.
func (s *Sender) IncrBy(name string, n int64, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.Incr(name, n, ptags...)
}

// DecrBy method decrements metric value by n.
func (s *Sender) DecrBy(name string, n int64, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.Decr(name, n, ptags...)
}

// Timing method sends value to the timing metris.
func (s *Sender) Timing(name string, delta int64, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.Timing(name, delta, ptags...)
}

// PrecisionTiming method sends value to the timing metric, where value has type
// time.Duration.
func (s *Sender) PrecisionTiming(name string, delta time.Duration, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.PrecisionTiming(name, delta, ptags...)
}

// Gauge method sends value to the gauge metris.
func (s *Sender) Gauge(name string, value int64, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.Gauge(name, value, ptags...)
}

// GaugeFloat method sends value to the gauge metric, where value is a float number.
func (s *Sender) GaugeFloat(name string, value float64, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.FGauge(name, value, ptags...)
}

// GaugeDelta method sends delta to the gauge metris.
func (s *Sender) GaugeDelta(name string, delta int64, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.GaugeDelta(name, delta, ptags...)
}

// GaugeDeltaFloat method sends delta to the gauge metric, where delta is a float number.
func (s *Sender) GaugeDeltaFloat(name string, delta float64, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.FGaugeDelta(name, delta, ptags...)
}

// Set method sends value to the set metris.
func (s *Sender) Set(name string, value string, tags ...string) {
	if !s.isEnabled(name) {
		return
	}

	name, ptags := s.prepare(name, tags)
	s.statsd.SetAdd(name, value, ptags...)
}

// WithTags method appends common tags to sender.
func (s *Sender) WithTags(tags ...string) *Sender {
	ns := &Sender{
		config:      s.config,
		statsd:      s.statsd,
		tags:        make([]string, 0, 10),
		tagReplacer: s.tagReplacer,
	}

	ns.tags = append(ns.tags, s.tags...)
	ns.tags = append(ns.tags, tags...)

	return ns
}

// Close method performs correct closure of the sender.
func (s *Sender) Close() {
	if s.statsd != nil {
		s.statsd.Close()
	}
}

func (s *Sender) isEnabled(name string) bool {
	if s.config.Disable {
		return false
	}

	if len(s.config.MetricFilter) > 0 {
		enabled, ok := s.config.MetricFilter[name]

		if !ok || !enabled {
			return false
		}
	}

	return true
}

func (s *Sender) prepare(name string, tags []string) (string, []statsd.Tag) {
	if realName, ok := s.config.MetricAliases[name]; ok {
		name = realName
	}

	tags = append(s.tags, tags...)
	var ptags []statsd.Tag

	if s.config.TagFormat == tagFormatInName {
		name = s.appendTags(name, tags)
	} else {
		ptags = prepareTags(tags)
	}

	return name, ptags
}

func (s *Sender) appendTags(name string, tags []string) string {
	tagsLen := len(tags)

	if tagsLen == 0 {
		return name
	} else if tagsLen%2 > 0 {
		tags = tags[:tagsLen-1]
	}

	for i := 1; i < tagsLen; i += 2 {
		if strings.Index(tags[i], tagSep) >= 0 {
			tags[i] = s.tagReplacer.Replace(tags[i])
		}

		name += tagSep + tags[i]
	}

	return name
}

func prepareTags(tags []string) []statsd.Tag {
	tagsLen := len(tags)
	ptags := make([]statsd.Tag, 0, tagsLen)

	for i := 1; i < tagsLen; i += 2 {
		ptags = append(ptags,
			statsd.StringTag(tags[i-1], tags[i]))
	}

	return ptags
}
