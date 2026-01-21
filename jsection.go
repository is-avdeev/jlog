package jlog

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"go.uber.org/zap/zapcore"
)

type record_t struct {
	level   zapcore.Level
	message string
}

type records_t []record_t

// JSection - JLogger parts separated by ID
type JSection struct {
	description string
	records     records_t
}

func NewJSection(description string) *JSection {
	return &JSection{
		description: description,
		records:     make(records_t, 0),
	}
}

func (s *JSection) write(lvl zapcore.Level, msg string) {
	if s.records == nil {
		s.records = make(records_t, 0)
	}

	s.records = append(s.records, record_t{
		level:   lvl,
		message: fmt.Sprintf("%s    %s", time.Now().Format(LogTimeFormat), msg),
	})
}

func (s *JSection) Records(level zapcore.Level) any {
	s.description = strings.ReplaceAll(s.description, ",", "")

	msgs := make([]string, 0)
	for _, r := range s.records {
		if r.level >= level {
			msgs = append(msgs, r.message)
		}
	}

	fields := []reflect.StructField{{
		Name: "Name",
		Type: reflect.TypeFor[[]string](),
		Tag:  reflect.StructTag(fmt.Sprintf(`json:"%s"`, s.description)),
	}}

	t := reflect.StructOf(fields)

	v := reflect.New(t).Elem()
	if v.Field(0).CanSet() {
		v.Field(0).Set(reflect.ValueOf(msgs))
	}

	return v.Addr().Interface()
}

func (s *JSection) Debugf(template string, args ...any) {
	s.write(zapcore.DebugLevel, fmt.Sprintf(template, args...))
}

func (s *JSection) Infof(template string, args ...any) {
	s.write(zapcore.InfoLevel, fmt.Sprintf(template, args...))
}

func (s *JSection) Warnf(template string, args ...any) {
	s.write(zapcore.WarnLevel, fmt.Sprintf(template, args...))
}

func (s *JSection) Errorf(template string, args ...any) {
	s.write(zapcore.ErrorLevel, fmt.Sprintf(template, args...))
}
