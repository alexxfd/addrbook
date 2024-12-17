package log

import (
	"log"
)

func Debug(args ...interface{}) {
	log.Print(prepareArgsList(levelDebugPrefix, args...)...)
}

func Info(args ...interface{}) {
	log.Print(prepareArgsList(levelInfoPrefix, args...)...)
}

func Warn(args ...interface{}) {
	log.Print(prepareArgsList(levelWarnPrefix, args...)...)
}

func Error(args ...interface{}) {
	log.Print(prepareArgsList(levelErrorPrefix, args...)...)
}

func Fatal(args ...interface{}) {
	log.Fatal(prepareArgsList(levelFatalPrefix, args...)...)
}

func Debugf(format string, args ...interface{}) {
	log.Printf(levelDebugPrefix+" "+format, args...)
}

func Infof(format string, args ...interface{}) {
	log.Printf(levelInfoPrefix+" "+format, args...)
}

func Warnf(format string, args ...interface{}) {
	log.Printf(levelWarnPrefix+" "+format, args...)
}

func Errorf(format string, args ...interface{}) {
	log.Printf(levelErrorPrefix+" "+format, args...)
}

func Fatalf(format string, args ...interface{}) {
	log.Fatalf(levelFatalPrefix+" "+format, args...)
}

func prepareArgsList(prefix string, args ...interface{}) []interface{} {
	argsList := make([]interface{}, 1, len(args)+1)
	argsList[0] = prefix
	return append(argsList, args...)
}

const (
	levelDebugPrefix = "[DEBUG] "
	levelInfoPrefix  = "[INFO] "
	levelWarnPrefix  = "[WARN] "
	levelErrorPrefix = "[ERROR] "
	levelFatalPrefix = "[FATAL] "
)
