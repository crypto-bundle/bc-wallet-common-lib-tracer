package opentracing

import (
	"time"
)

type JaegerConfig struct {
	Host                string        `envconfig:"JAEGER_AGENT_HOST"`
	Port                uint32        `envconfig:"JAEGER_AGENT_PORT"`
	SamplerType         string        `envconfig:"JAEGER_SAMPLER_TYPE" default:"ratelimiting"`
	SamplerParam        float64       `envconfig:"JAEGER_SAMPLER_PARAM" default:"100"` // limit per second
	FlushIntervalBuffer time.Duration `envconfig:"JAEGER_BUFFER_FLUSH_INTERVAL" default:"1s"`
}

func (c *JaegerConfig) GetHost() string {
	return c.Host
}

func (c *JaegerConfig) GetPort() uint32 {
	return c.Port
}

func (c *JaegerConfig) GetSamplerType() string {
	return c.SamplerType
}

func (c *JaegerConfig) GetSamplerParam() float64 {
	return c.SamplerParam
}

func (c *JaegerConfig) GetSFlushBufferInterva() time.Duration {
	return c.FlushIntervalBuffer
}

// Prepare variables to static configuration
func (c *JaegerConfig) Prepare() error {
	return nil
}

func (c *JaegerConfig) PrepareWith(dependCfgList ...interface{}) error {
	return nil
}
