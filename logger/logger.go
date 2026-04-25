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

		// --- OUTPUT 1: file app.log (semua level) ---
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

		// gabungkan semua output
		core := zapcore.NewTee(appFileCore, errorFileCore, consoleCore)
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
