package jlog

import (
	"encoding/json"
	"fmt"
	"reflect"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	LogTimeFormat string = "2006-01-02 15:04:05.000"
)

// JLogger - logs in JSON format for zap.SugaredLogger
type JLogger struct {
	title    string
	sections map[int64]*JSection
	level    zapcore.Level
}

func NewJLogger(title string, production bool) *JLogger {
	lvl := zapcore.DebugLevel
	if production {
		lvl = zapcore.InfoLevel
	}

	return &JLogger{
		title:    title,
		sections: map[int64]*JSection{},
		level:    lvl,
	}
}

func (s *JLogger) AddSection(key int64, description string) *JSection {
	_, ok := s.sections[key]
	if !ok {
		s.sections[key] = NewJSection(description)
	}

	return s.sections[key]
}

func (s *JLogger) Section(key int64) *JSection {
	section, ok := s.sections[key]
	if !ok {
		section = NewJSection("no description")

		s.sections[key] = section
	}

	return section
}

func (s *JLogger) Log(sl *zap.SugaredLogger) {
	if s.sections == nil {
		return
	}

	summary := []any{}
	for _, section := range s.sections {
		summary = append(summary, section.Records(s.level))
	}

	fields := []reflect.StructField{{
		Name: "Name",
		Type: reflect.TypeFor[[]any](),
		Tag:  reflect.StructTag(fmt.Sprintf(`json:"%s"`, s.title)),
	}}

	t := reflect.StructOf(fields)
	v := reflect.New(t).Elem()
	if v.Field(0).CanSet() {
		v.Field(0).Set(reflect.ValueOf(summary))
	}

	encodedLog, err := json.Marshal(v.Addr().Interface())
	if err != nil {
		sl.Warnf("Failed to encode jLog: %v", err)

		return
	}

	sl.Info(string(encodedLog))
}
