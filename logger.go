package main

import "fmt"

type Logger interface {
	Log(message string)
}

// =======================================================//
type ConsoleLogger struct {
}

func NewConsoleLogger() *ConsoleLogger {
	return &ConsoleLogger{}
}

func (l *ConsoleLogger) Log(message string) {
	fmt.Println(message)
}

// =======================================================//
type FileLogger struct{}

func NewFileLogger() *FileLogger {
	return &FileLogger{}
}

func (l *FileLogger) Log(message string) {
	fmt.Println(message)
}

// =======================================================//

type ThirdPartyLogger struct{}

func NewThirdPartyLogger() *ThirdPartyLogger {
	return &ThirdPartyLogger{}
}

func (l *ThirdPartyLogger) Log(message string) {
	fmt.Println(message)
}

// type ConsoleLogger struct {
// }

// func NewConsoleLogger() *ConsoleLogger {
// 	return &ConsoleLogger{}
// }

// func (i *ConsoleLogger) Log(message string) {
// 	fmt.Println(message)
// }

// type FileLogger struct{}

// func NewFileLogger() *FileLogger {
// 	return &FileLogger{}
// }

// func (f *FileLogger) Log(message string) {
// 	fmt.Println(message)
// }
