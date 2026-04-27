package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	Log  *zap.Logger
	once sync.Once
)

// rabbitMQCore: custom zapcore agar setiap log juga dikirim ke RabbitMQ
type rabbitMQCore struct {
	encoder zapcore.Encoder
	level   zapcore.LevelEnabler
}

func (r *rabbitMQCore) Enabled(level zapcore.Level) bool {
	return r.level.Enabled(level)
}

func (r *rabbitMQCore) With(fields []zapcore.Field) zapcore.Core {
	clone := *r
	clone.encoder = r.encoder.Clone()
	for _, f := range fields {
		f.AddTo(clone.encoder)
	}
	return &clone
}

func (r *rabbitMQCore) Check(entry zapcore.Entry, checked *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if r.Enabled(entry.Level) {
		return checked.AddCore(entry, r)
	}
	return checked
}

func (r *rabbitMQCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	buf, err := r.encoder.EncodeEntry(entry, fields)
	if err != nil {
		return err
	}
	// async agar tidak block request
	go publishToRabbitMQ(buf.Bytes())
	return nil
}

func (r *rabbitMQCore) Sync() error { return nil }

func Init() {
	once.Do(func() {
		// buat folder logs kalau belum ada
		if err := os.MkdirAll("logs", os.ModePerm); err != nil {
			panic("Failed to create logs directory: " + err.Error())
		}

		// encoder config — format tiap field di log
		encoderConfig := zapcore.EncoderConfig{
			TimeKey:      "timestamp",
			LevelKey:     "level",
			MessageKey:   "message",
			CallerKey:    "caller",
			EncodeTime:   zapcore.ISO8601TimeEncoder,    // format waktu: 2024-01-15T10:30:00.000Z
			EncodeLevel:  zapcore.LowercaseLevelEncoder, // format level: info, error, warn
			EncodeCaller: zapcore.ShortCallerEncoder,    // format caller: handlers/auth.go:45
		}

		// --- OUTPUT 1: file app.log (semua level) ---
		appLogFile, _ := os.OpenFile("logs/app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		appFileCore := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig), // format log: JSON
			zapcore.AddSync(appLogFile),
			zapcore.DebugLevel, // log semua level (debug ke atas)
		)

		// --- OUTPUT 2: file error.log (hanya error & fatal) ---
		errorLogFile, _ := os.OpenFile("logs/error.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		errorFileCore := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(errorLogFile),
			zapcore.ErrorLevel, // hanya error & fatal
		)

		// --- OUTPUT 3: terminal ---
		consoleCore := zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig), // format log: human-readable
			zapcore.AddSync(os.Stdout),               // output ke terminal
			zapcore.DebugLevel,                       // log semua level ke terminal
		)

		// RabbitMQ core — kirim log level Info ke atas (Info, Warn, Error)
		mqCore := &rabbitMQCore{
			encoder: zapcore.NewJSONEncoder(encoderConfig),
			level:   zapcore.InfoLevel, // kirim log Info ke atas
		}

		// gabungkan semua output
		core := zapcore.NewTee(appFileCore, errorFileCore, consoleCore, mqCore)
		Log = zap.New(core, zap.AddCaller()) // tambahkan caller info (file:line)
	})
}

// helper functions agar lebih mudah dipanggil
func Info(msg string, fields ...zap.Field) { // fields: tambahan info seperti zap.String("user", "john")
	Log.Info(msg, fields...) // contoh pemanggilan: logger.Info("User logged in", zap.String("user", "john"))
}

func Error(msg string, fields ...zap.Field) {
	Log.Error(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	Log.Warn(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	Log.Fatal(msg, fields...)
}
