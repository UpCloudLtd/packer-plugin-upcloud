package driver

import "github.com/UpCloudLtd/upcloud-go-api/v8/upcloud/request"

// PrepareCreateRequest exposes the server request construction to the external tests.
func PrepareCreateRequest(opts *ServerOpts) *request.CreateServerRequest {
	d := &driver{config: &DriverConfig{}}
	return d.prepareCreateRequest(opts)
}
