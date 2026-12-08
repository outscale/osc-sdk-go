module github.com/outscale/osc-sdk-go/services/metadata/v3

go 1.26.0

require (
	github.com/outscale/osc-sdk-go/v3 v3.0.0-rc.8
	github.com/stretchr/testify v1.12.1
)

replace github.com/outscale/osc-sdk-go/v3 => ../../

require (
	github.com/aws/smithy-go/aws-http-auth v1.2.2 // indirect
	github.com/benbjohnson/clock v1.3.0 // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.8 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	go.uber.org/ratelimit v0.3.1 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)
