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

func Debug(args ...interface{}) {
	defaultLogger.Print(prepareArgsList(levelDebugPrefix, args...)...)
}

func Debugf(format string, args ...interface{}) {
	defaultLogger.Printf(levelDebugPrefix+" "+format, args...)
}

func Info(args ...interface{}) {
	defaultLogger.Print(prepareArgsList(levelInfoPrefix, args...)...)
}

func Infof(format string, args ...interface{}) {
	defaultLogger.Printf(levelInfoPrefix+" "+format, args...)
}

func Warn(args ...interface{}) {
	defaultLogger.Print(prepareArgsList(levelWarnPrefix, args...)...)
}

func Warnf(format string, args ...interface{}) {
	defaultLogger.Printf(levelWarnPrefix+" "+format, args...)
}

func Error(args ...interface{}) {
	defaultLogger.Print(prepareArgsList(levelErrorPrefix, args...)...)
}

func Errorf(format string, args ...interface{}) {
	defaultLogger.Printf(levelErrorPrefix+" "+format, args...)
}

func Fatal(args ...interface{}) {
	defaultLogger.Fatal(prepareArgsList(levelFatalPrefix, args...)...)
}

func Fatalf(format string, args ...interface{}) {
	defaultLogger.Fatalf(levelFatalPrefix+" "+format, args...)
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

// TODO addrbook: ? заиспользовать zap logger ?
/*
package log

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Config struct {
	Level             string `yaml:"level"`
	Development       bool   `yaml:"development"`
	DisableCaller     bool   `yaml:"disableCaller"`
	DisableStacktrace bool   `yaml:"disableStacktrace"`
}

var logLevels = map[string]zapcore.Level{
	"INFO":  zapcore.InfoLevel,
	"WARN":  zapcore.WarnLevel,
	"ERROR": zapcore.ErrorLevel,
	"DEBUG": zapcore.DebugLevel,
}

func (c *Config) Validate() bool {
	_, defined := logLevels[c.Level]
	return defined
}

func (c *Config) Default() {
	c.Level = "DEBUG"
	c.Development = true
}

type ctxZapLogger struct {
	cfg    *Config
	logger *zap.SugaredLogger
	opts   []zap.Option
}

func (c *ctxZapLogger) Ctx(ctx context.Context) Logger {
	ctxLogger := c.logger
	if rid := ctx.Value("rid"); rid != nil {
		ctxLogger = ctxLogger.With(zap.Any("rid", rid))
	}

	return &ctxZapLogger{
		cfg:    c.cfg,
		logger: ctxLogger,
	}
}

func (c *ctxZapLogger) Info(args ...interface{}) {
	c.logger.Info(args...)
}

func (c *ctxZapLogger) Infof(template string, args ...interface{}) {
	c.logger.Infof(template, args...)
}

func (c *ctxZapLogger) Warn(args ...interface{}) {
	c.logger.Warn(args...)
}

func (c *ctxZapLogger) Warnf(template string, args ...interface{}) {
	c.logger.Warnf(template, args...)
}

func (c *ctxZapLogger) Debug(args ...interface{}) {
	c.logger.Debug(args...)
}

func (c *ctxZapLogger) Debugf(template string, args ...interface{}) {
	c.logger.Debugf(template, args...)
}

func (c *ctxZapLogger) Error(args ...interface{}) {
	c.logger.Error(args...)
}

func (c *ctxZapLogger) Errorf(template string, args ...interface{}) {
	c.logger.Errorf(template, args...)
}

func (c *ctxZapLogger) Fatal(args ...interface{}) {
	c.logger.Fatal(args...)
}

func (c *ctxZapLogger) Fatalf(template string, args ...interface{}) {
	c.logger.Fatalf(template, args...)
}

func NewCtxZapLogger(cfg Config) (Logger, error) {
	opts := []zap.Option{
		zap.IncreaseLevel(logLevels[cfg.Level]),
		zap.AddCallerSkip(1),
		zap.WithCaller(!cfg.DisableCaller),
	}

	if !cfg.DisableStacktrace {
		opts = append(opts, zap.AddStacktrace(zap.ErrorLevel))
	}

	logger, err := zap.NewDevelopment(opts...)
	if err != nil {
		return nil, err
	}

	return &ctxZapLogger{
		cfg:    &cfg,
		logger: logger.Sugar(),
		opts:   opts,
	}, nil
}

*/
