package log

import (
	"log"
)

func init() {
	defaultLogger.level = LevelDebug
}

func NewLogger(level logLevel) loggerImpl {
	return loggerImpl{level: level}
}

func SetLevel(level logLevel) {
	defaultLogger.setLevel(level)
}

// TODO addrbook: сделать настройку уровня логгирования

func Debug(args ...interface{}) {
	log.Print(prepareArgsList(levelDebugPrefix, args...)...)
}

func Debugf(format string, args ...interface{}) {
	log.Printf(levelDebugPrefix+" "+format, args...)
}

func Info(args ...interface{}) {
	log.Print(prepareArgsList(levelInfoPrefix, args...)...)
}

func Infof(format string, args ...interface{}) {
	log.Printf(levelInfoPrefix+" "+format, args...)
}

func Warn(args ...interface{}) {
	log.Print(prepareArgsList(levelWarnPrefix, args...)...)
}

func Warnf(format string, args ...interface{}) {
	log.Printf(levelWarnPrefix+" "+format, args...)
}

func Error(args ...interface{}) {
	log.Print(prepareArgsList(levelErrorPrefix, args...)...)
}

func Errorf(format string, args ...interface{}) {
	log.Printf(levelErrorPrefix+" "+format, args...)
}

func Fatal(args ...interface{}) {
	log.Fatal(prepareArgsList(levelFatalPrefix, args...)...)
}

func Fatalf(format string, args ...interface{}) {
	log.Fatalf(levelFatalPrefix+" "+format, args...)
}

func (l loggerImpl) Debug(args ...interface{}) {
	if l.level >= LevelDebug {
		log.Print(prepareArgsList(levelDebugPrefix, args...)...)
	}
}

func (l loggerImpl) Debugf(format string, args ...interface{}) {
	if l.level >= LevelDebug {
		log.Printf(levelDebugPrefix+" "+format, args...)
	}
}

func (l loggerImpl) Info(args ...interface{}) {
	if l.level >= LevelInfo {
		log.Print(prepareArgsList(levelInfoPrefix, args...)...)
	}
}

func (l loggerImpl) Infof(format string, args ...interface{}) {
	if l.level >= LevelInfo {
		log.Printf(levelInfoPrefix+" "+format, args...)
	}
}

func (l loggerImpl) Warn(args ...interface{}) {
	if l.level >= LevelWarn {
		log.Print(prepareArgsList(levelWarnPrefix, args...)...)
	}
}

func (l loggerImpl) Warnf(format string, args ...interface{}) {
	if l.level >= LevelWarn {
		log.Printf(levelWarnPrefix+" "+format, args...)
	}
}

func (l loggerImpl) Error(args ...interface{}) {
	if l.level >= LevelError {
		log.Print(prepareArgsList(levelErrorPrefix, args...)...)
	}
}

func (l loggerImpl) Errorf(format string, args ...interface{}) {
	if l.level >= LevelError {
		log.Printf(levelErrorPrefix+" "+format, args...)
	}
}

func (l loggerImpl) Fatal(args ...interface{}) {
	log.Fatal(prepareArgsList(levelFatalPrefix, args...)...)
}

func (l loggerImpl) Fatalf(format string, args ...interface{}) {
	log.Fatalf(levelFatalPrefix+" "+format, args...)
}

func (l *loggerImpl) setLevel(level logLevel) {
	l.level = level
}

func prepareArgsList(prefix string, args ...interface{}) []interface{} {
	argsList := make([]interface{}, 1, len(args)+1)
	argsList[0] = prefix
	return append(argsList, args...)
}

var (
	defaultLogger loggerImpl
)

type (
	logLevel uint8

	loggerImpl struct {
		level logLevel
	}
)

const (
	LevelDebug = logLevel(iota + 1)
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

const (
	levelDebugPrefix = "[DEBUG] "
	levelInfoPrefix  = "[INFO] "
	levelWarnPrefix  = "[WARN] "
	levelErrorPrefix = "[ERROR] "
	levelFatalPrefix = "[FATAL] "
)
