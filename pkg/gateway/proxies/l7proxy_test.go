package proxies

import (
	"context"
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/docker/mcp-gateway/pkg/docker"
)

type fakeProxyDockerClient struct {
	docker.Client
}

func (f *fakeProxyDockerClient) PullImage(context.Context, string) error {
	return nil
}

func (f *fakeProxyDockerClient) StartContainer(context.Context, string, container.Config, container.HostConfig, network.NetworkingConfig) error {
	return nil
}

func TestRunL7ProxyEnv(t *testing.T) {
	target := &TargetConfig{NetworkName: "docker-mcp-proxies-int"}

	proxyName, err := runL7Proxy(
		t.Context(),
		&fakeProxyDockerClient{},
		target,
		"docker-mcp-proxies-ext",
		[]Proxy{{Protocol: HTTP, Hostname: "api.search.brave.com", Port: 443}},
		false,
	)
	require.NoError(t, err)
	require.NotEmpty(t, proxyName)

	expectedProxyURL := "http://" + proxyName + ":8080"
	assert.Equal(t, []string{
		"http_proxy=" + expectedProxyURL,
		"https_proxy=" + expectedProxyURL,
		"HTTP_PROXY=" + expectedProxyURL,
		"HTTPS_PROXY=" + expectedProxyURL,
		"NODE_USE_ENV_PROXY=1",
	}, target.Env)
}
