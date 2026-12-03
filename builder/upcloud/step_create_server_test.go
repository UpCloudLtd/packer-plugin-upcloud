//go:build !integration

package upcloud_test

import (
	"context"
	"errors"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	"github.com/UpCloudLtd/packer-plugin-upcloud/builder/upcloud"
	"github.com/UpCloudLtd/packer-plugin-upcloud/internal/driver"
)

// fakeDriver records calls. Methods it does not override panic through the nil embedded interface.
type fakeDriver struct {
	driver.Driver
	stopErr   error
	deleted   bool
	deleteErr error
}

func (f *fakeDriver) StopServer(_ context.Context, _ string) error {
	return f.stopErr
}

func (f *fakeDriver) DeleteServer(_ context.Context, _ string) error {
	f.deleted = true
	return f.deleteErr
}

func TestStepCreateServer_CleanupDeletesServerWhenStopFails(t *testing.T) {
	t.Parallel()

	d := &fakeDriver{stopErr: errors.New("stop failed")}
	state := new(multistep.BasicStateBag)
	state.Put("server_uuid", "uuid-1")
	state.Put("server_title", "test-server")
	state.Put("ui", &packer.MockUi{})
	state.Put("driver", driver.Driver(d))

	(&upcloud.StepCreateServer{}).Cleanup(state)

	if !d.deleted {
		t.Fatal("expected DeleteServer to run after StopServer failed")
	}
}
