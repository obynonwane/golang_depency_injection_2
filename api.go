package main

type APIService struct {
	// consoleLogger *ConsoleLogger
	// fileLogger *FileLogger
	logger Logger
}

func NewAPIService(logger Logger) *APIService {
	return &APIService{
		logger: logger,
	}
}

func (a *APIService) Get(data string) string {
	a.logger.Log(data)

	return data
}
