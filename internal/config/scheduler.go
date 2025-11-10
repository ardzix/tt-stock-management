package config

import (
	"errors"
	"time"

	"github.com/go-co-op/gocron"
)

var scheduler *gocron.Scheduler

func InitScheduler() {
	scheduler = gocron.NewScheduler(time.UTC)
}

func GetScheduler() (*gocron.Scheduler, error) {
	if scheduler == nil {
		return nil, errors.New("scheduler not initialized")
	}

	return scheduler, nil
}
