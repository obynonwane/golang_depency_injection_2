package main

func main() {
	// logger := NewConsoleLogger() // Intantiate a logger
	// fileLogger := NewFileLogger()
	fileLogger := NewFileLogger()
	api := NewAPIService(fileLogger) // instantiate api service
	api.Get("Hello, World")
}
