package global

import (
	"github.com/tomatopunk/kernel-trace/pkg/config"
)

type ContextInfo struct {
	Config *config.Config
}

func NewContextInfo(config *config.Config) *ContextInfo {
	return &ContextInfo{
		Config: config,
	}
}
