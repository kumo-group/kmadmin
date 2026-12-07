package main

import (
	"github.com/kumo-group/kmadmin/core/global"
	"go.uber.org/zap"
)

func initializeStandaloneLogger() error {
	logger, err := zap.NewDevelopment()
	if err != nil {
		return err
	}

	global.KMA_LOG = logger
	zap.ReplaceGlobals(logger)
	return nil
}
