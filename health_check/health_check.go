package healthcheck

import (
	"net/http"
	"sync"

	healthcheckpkg "github.com/non26/tradepkg/pkg/bn/health_check"
)

type IHealthCheck interface {
	BotHealthCheck() error
	BotBnHealthCheck() error
	TradethingHealthCheck() error
	AdaptorHealthCheck() error
}

type healthCheck struct {
	path   string
	method string
}

func NewHealthCheck() IHealthCheck {
	return &healthCheck{
		path:   healthcheckpkg.PATH_HEALTHCHECK,
		method: http.MethodGet,
	}
}

func InvokeBotLambda(healthCheck IHealthCheck, wg *sync.WaitGroup) {
	defer wg.Done()
	healthCheck.BotHealthCheck()
}

func InvokeBotBnLambda(healthCheck IHealthCheck, wg *sync.WaitGroup) {
	defer wg.Done()
	healthCheck.BotBnHealthCheck()
}

func InvokeTradethingLambda(healthCheck IHealthCheck, wg *sync.WaitGroup) {
	defer wg.Done()
	healthCheck.TradethingHealthCheck()
}

func InvokeAdaptorLambda(healthCheck IHealthCheck, wg *sync.WaitGroup) {
	defer wg.Done()
	healthCheck.AdaptorHealthCheck()
}
