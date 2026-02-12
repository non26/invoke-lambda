package main

import (
	"context"
	"encoding/json"
	healthcheck "invokelambda/health_check"
	"log"
	"sync"

	"github.com/aws/aws-lambda-go/lambda"
)

func HandleRequest(ctx context.Context, event json.RawMessage) error {
	_healthCheck := healthcheck.NewHealthCheck()
	var wg sync.WaitGroup
	wg.Add(4)

	go healthcheck.InvokeBotLambda(_healthCheck, &wg)
	go healthcheck.InvokeBotBnLambda(_healthCheck, &wg)
	go healthcheck.InvokeTradethingLambda(_healthCheck, &wg)
	go healthcheck.InvokeAdaptorLambda(_healthCheck, &wg)

	wg.Wait()
	log.Printf("Successfully invoked all lambdas")
	return nil
}

func main() {
	lambda.Start(HandleRequest)
}
