package main

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/certimate-go/certimate/pkg/core"
	upstream "github.com/go-acme/lego/v5/providers/dns/mythicbeasts"
)

const (
	providerType = "mythicbeasts-dns"
	accessType   = "mythicbeasts-dns"
)

type accessConfig struct {
	ClientId     setting `json:"clientId"`
	ClientSecret setting `json:"clientSecret"`
}

func (c accessConfig) validate() error {
	return nil
}

type providerConfig struct {
	dnsSettings
	ApiEndpoint     setting `json:"apiEndpoint"`
	AuthApiEndpoint setting `json:"authApiEndpoint"`
	HttpTimeout     setting `json:"httpTimeout"`
}

func newChallenger(access accessConfig, opts providerConfig) (core.ACMEChallenger, error) {
	if err := access.validate(); err != nil {
		return nil, err
	}
	values := map[string]string{
		"MYTHICBEASTS_CLIENT_ID":         string(access.ClientId),
		"MYTHICBEASTS_CLIENT_SECRET":     string(access.ClientSecret),
		"MYTHICBEASTS_API_ENDPOINT":      string(opts.ApiEndpoint),
		"MYTHICBEASTS_AUTH_API_ENDPOINT": string(opts.AuthApiEndpoint),
		"MYTHICBEASTS_HTTP_TIMEOUT":      string(opts.HttpTimeout),
	}
	if opts.TTL > 0 {
		values["MYTHICBEASTS_TTL"] = strconv.Itoa(opts.TTL)
	}
	restore, err := withEnvironment(values)
	if err != nil {
		return nil, err
	}
	defer restore()
	return upstream.NewDNSProvider()
}

func (*server) RuntimeConfig(context.Context) (json.RawMessage, error) {
	defaults, err := upstream.NewDefaultConfig()
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{
		"propagation_timeout_seconds":          defaults.PropagationTimeout / time.Second,
		"propagation_polling_interval_seconds": defaults.PollingInterval / time.Second,
		"sequential":                           false,
		"sequence_interval_seconds":            0,
	})
}
