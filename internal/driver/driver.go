package driver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/UpCloudLtd/upcloud-go-api/credentials"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud/client"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud/request"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud/service"
)

const (
	DefaultPlan                      string = "1xCPU-2GB"
	DefaultHostname                  string = "custom"
	EnvConfigUsername                string = "UPCLOUD_USERNAME"
	EnvConfigPassword                string = "UPCLOUD_PASSWORD"
	EnvConfigAPIToken                string = "UPCLOUD_TOKEN"
	EnvConfigUsernameLegacy          string = "UPCLOUD_API_USER"
	EnvConfigPasswordLegacy          string = "UPCLOUD_API_PASSWORD"
	upcloudErrorCodeMetadataDisabled string = "METADATA_DISABLED_ON_CLOUD-INIT"
)

type (
	// ServerManager handles server lifecycle operations.
	ServerManager interface {
		CreateServer(ctx context.Context, opts *ServerOpts) (*upcloud.ServerDetails, error)
		DeleteServer(ctx context.Context, serverUUID string) error
		StopServer(ctx context.Context, serverUUID string) error
		// TODO: rename method or split into two separate method GetStorageByUUID and GetTemplateByName
		GetServerStorages(ctx context.Context, serverUUID string) ([]upcloud.ServerStorageDevice, error)
	}

	// StorageManager handles storage operations.
	StorageManager interface {
		GetStorage(ctx context.Context, storageUUID, templateName string) (*upcloud.Storage, error)
		RenameStorage(ctx context.Context, storageUUID, name string) (*upcloud.Storage, error)
		// SetStorageLabels replaces the labels of the storage with the given ones.
		SetStorageLabels(ctx context.Context, storageUUID string, labels map[string]string) (*upcloud.Storage, error)
		CloneStorage(ctx context.Context, storageUUID, zone, title, tier string) (*upcloud.Storage, error)
		CreateTemplateStorage(ctx context.Context, title, zone string, size int, tier string) (*upcloud.Storage, error)
		ImportStorage(ctx context.Context, storageUUID, contentType string, f io.Reader) (*upcloud.StorageImportDetails, error)
		WaitStorageOnline(ctx context.Context, storageUUID string) (*upcloud.Storage, error)
		DeleteStorage(ctx context.Context, storageUUID string) error
	}

	// TemplateManager handles template operations.
	TemplateManager interface {
		GetTemplateByName(ctx context.Context, name, zone string) (*upcloud.Storage, error)
		CreateTemplate(ctx context.Context, storageUUID, templateTitle string, templateLabels map[string]string) (*upcloud.Storage, error)
		DeleteTemplate(ctx context.Context, templateUUID string) error
	}

	// ZoneManager handles zone operations.
	ZoneManager interface {
		GetAvailableZones(ctx context.Context) []string
	}

	// Driver combines all management interfaces.
	Driver interface {
		ServerManager
		StorageManager
		TemplateManager
		ZoneManager
	}

	driver struct {
		svc    *service.Service
		config *DriverConfig
	}

	DriverConfig struct {
		Username    string
		Password    string
		Token       string
		Timeout     time.Duration
		SSHUsername string
	}

	// StorageDevice describes a storage device to create or clone onto the server.
	StorageDevice struct {
		UUID string
		Size int
		Tier string
	}

	ServerOpts struct {
		ServerPlan   string
		Zone         string
		SSHPublicKey string
		Networking   []request.CreateServerInterface

		// Storage devices in device order: the server boots from the first one.
		Storage []StorageDevice
	}
)

func NewDriver(c *DriverConfig) Driver {
	var cl *client.Client

	// Use API token if provided, otherwise fall back to username/password
	if c.Token != "" {
		// TODO: Update this with a proper token auth wrapper when upcloud-go-api supports it
		cl = client.New("", "", client.WithBearerAuth(c.Token))
	} else {
		cl = client.New(c.Username, c.Password)
	}

	svc := service.New(cl)
	return &driver{
		svc:    svc,
		config: c,
	}
}

func (d *driver) CreateServer(ctx context.Context, opts *ServerOpts) (*upcloud.ServerDetails, error) {
	// Create server
	request := d.prepareCreateRequest(opts)
	response, err := d.svc.CreateServer(ctx, request)
	if err != nil {
		var upcloudErr *upcloud.Problem
		if errors.As(err, &upcloudErr) && upcloudErr.ErrorCode() == upcloudErrorCodeMetadataDisabled {
			request.Metadata = upcloud.True
			if response, err = d.svc.CreateServer(ctx, request); err != nil {
				return nil, fmt.Errorf("error creating metadata enabled server: %w", err)
			}
		} else {
			return nil, fmt.Errorf("error creating server: %w", err)
		}
	}

	// Wait for server to start
	err = d.waitDesiredState(ctx, response.UUID, upcloud.ServerStateStarted)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func (d *driver) DeleteServer(ctx context.Context, serverUUID string) error {
	err := d.svc.DeleteServerAndStorages(ctx, &request.DeleteServerAndStoragesRequest{
		UUID: serverUUID,
	})
	if err != nil {
		return fmt.Errorf("failed to delete server %s and its storages: %w", serverUUID, err)
	}
	return nil
}

func (d *driver) StopServer(ctx context.Context, serverUUID string) error {
	// Ensure the instance is not in maintenance state
	err := d.waitUndesiredState(ctx, serverUUID, upcloud.ServerStateMaintenance)
	if err != nil {
		return err
	}

	// Check current server state and do nothing if already stopped
	response, err := d.getServerDetails(ctx, serverUUID)
	if err != nil {
		return err
	}

	if response.State == upcloud.ServerStateStopped {
		return nil
	}

	// Stop server
	_, err = d.svc.StopServer(ctx, &request.StopServerRequest{
		UUID: serverUUID,
	})
	if err != nil {
		return fmt.Errorf("failed to stop server: %w", err)
	}

	// Wait for server to stop
	err = d.waitDesiredState(ctx, serverUUID, upcloud.ServerStateStopped)
	if err != nil {
		return err
	}
	return nil
}

func (d *driver) CreateTemplate(ctx context.Context, serverStorageUUID, templateTitle string, templateLabels map[string]string) (*upcloud.Storage, error) {
	response, err := d.svc.TemplatizeStorage(ctx, &request.TemplatizeStorageRequest{
		UUID:  serverStorageUUID,
		Title: templateTitle,
	})
	if err != nil {
		return nil, fmt.Errorf("error creating image: %w", err)
	}
	storage, err := d.WaitStorageOnline(ctx, response.UUID)
	if err != nil {
		return nil, fmt.Errorf("error waiting for image to become online: %w", err)
	}

	if len(templateLabels) > 0 {
		storage, err = d.SetStorageLabels(ctx, response.UUID, templateLabels)
		if err != nil {
			return nil, fmt.Errorf("error setting labels for image: %w", err)
		}
	}
	return storage, nil
}

func (d *driver) SetStorageLabels(ctx context.Context, storageUUID string, storageLabels map[string]string) (*upcloud.Storage, error) {
	labels := make([]upcloud.Label, 0, len(storageLabels))
	for k, v := range storageLabels {
		labels = append(labels, upcloud.Label{
			Key:   k,
			Value: v,
		})
	}

	response, err := d.svc.ModifyStorage(ctx, &request.ModifyStorageRequest{
		UUID:   storageUUID,
		Labels: &labels,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to set labels of storage %s: %w", storageUUID, err)
	}
	return &response.Storage, nil
}

func (d *driver) WaitStorageOnline(ctx context.Context, storageUUID string) (*upcloud.Storage, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, d.config.Timeout)
	defer cancel()

	details, err := d.svc.WaitForStorageState(timeoutCtx, &request.WaitForStorageStateRequest{
		UUID:         storageUUID,
		DesiredState: upcloud.StorageStateOnline,
	})
	if err != nil {
		return nil, fmt.Errorf("error while waiting for storage to change state to 'online': %w", err)
	}
	return &details.Storage, nil
}

func (d *driver) GetTemplateByName(ctx context.Context, name, zone string) (*upcloud.Storage, error) {
	response, err := d.svc.GetStorages(ctx, &request.GetStoragesRequest{
		Type: upcloud.StorageTypeTemplate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get template storages: %w", err)
	}

	for _, s := range response.Storages {
		if strings.EqualFold(s.Title, name) && (zone != "" && zone == s.Zone) {
			return &s, nil
		}
	}

	return nil, fmt.Errorf("failed to find storage by name %q", name)
}

// fetch storage by uuid or name.
func (d *driver) GetStorage(ctx context.Context, storageUUID, storageName string) (*upcloud.Storage, error) {
	if storageUUID != "" {
		storage, err := d.getStorageByUUID(ctx, storageUUID)
		if err != nil {
			return nil, fmt.Errorf("error retrieving storage by uuid %q: %w", storageUUID, err)
		}
		return storage, nil
	}

	if storageName != "" {
		storage, err := d.getStorageByName(ctx, storageName)
		if err != nil {
			return nil, fmt.Errorf("error retrieving storage by name %q: %w", storageName, err)
		}
		return storage, nil
	}
	return nil, errors.New("error retrieving storage")
}

func (d *driver) RenameStorage(ctx context.Context, storageUUID, name string) (*upcloud.Storage, error) {
	details, err := d.svc.ModifyStorage(ctx, &request.ModifyStorageRequest{
		UUID:  storageUUID,
		Title: name,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to rename storage %s to %s: %w", storageUUID, name, err)
	}

	return d.WaitStorageOnline(ctx, details.UUID)
}

func (d *driver) CreateTemplateStorage(ctx context.Context, title, zone string, size int, tier string) (*upcloud.Storage, error) {
	storage, err := d.svc.CreateStorage(ctx, &request.CreateStorageRequest{
		Size:  size,
		Tier:  tier,
		Title: title,
		Zone:  zone,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create template storage %s in zone %s: %w", title, zone, err)
	}
	return d.WaitStorageOnline(ctx, storage.UUID)
}

func (d *driver) ImportStorage(ctx context.Context, storageUUID, contentType string, f io.Reader) (*upcloud.StorageImportDetails, error) {
	if _, err := d.svc.CreateStorageImport(ctx, &request.CreateStorageImportRequest{
		StorageUUID:    storageUUID,
		ContentType:    contentType,
		Source:         "direct_upload",
		SourceLocation: f,
	}); err != nil {
		return nil, fmt.Errorf("failed to create storage import for %s: %w", storageUUID, err)
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, d.config.Timeout)
	defer cancel()

	result, err := d.svc.WaitForStorageImportCompletion(timeoutCtx, &request.WaitForStorageImportCompletionRequest{
		StorageUUID: storageUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to wait for storage import completion for %s: %w", storageUUID, err)
	}
	return result, nil
}

func (d *driver) DeleteTemplate(ctx context.Context, templateUUID string) error {
	return d.DeleteStorage(ctx, templateUUID)
}

func (d *driver) DeleteStorage(ctx context.Context, storageUUID string) error {
	err := d.svc.DeleteStorage(ctx, &request.DeleteStorageRequest{
		UUID: storageUUID,
	})
	if err != nil {
		return fmt.Errorf("failed to delete storage %s: %w", storageUUID, err)
	}
	return nil
}

// CloneStorage clones a storage, optionally into another zone. The tier is not inherited from the
// source storage: the API falls back to maxiops when it is left out, so callers have to pass the
// tier they want explicitly to avoid silently changing it.
func (d *driver) CloneStorage(ctx context.Context, storageUUID, zone, title, tier string) (*upcloud.Storage, error) {
	response, err := d.svc.CloneStorage(ctx, &request.CloneStorageRequest{
		UUID:  storageUUID,
		Zone:  zone,
		Title: title,
		Tier:  tier,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to clone storage %s to zone %s with title %s: %w", storageUUID, zone, title, err)
	}
	return d.WaitStorageOnline(ctx, response.UUID)
}

func (d *driver) getStorageByUUID(ctx context.Context, storageUUID string) (*upcloud.Storage, error) {
	response, err := d.svc.GetStorageDetails(ctx, &request.GetStorageDetailsRequest{
		UUID: storageUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("error fetching storages: %w", err)
	}
	return &response.Storage, nil
}

func (d *driver) getStorageByName(ctx context.Context, storageName string) (*upcloud.Storage, error) {
	response, err := d.svc.GetStorages(ctx, &request.GetStoragesRequest{
		Type: upcloud.StorageTypeTemplate,
	})
	if err != nil {
		return nil, fmt.Errorf("error fetching storages: %w", err)
	}

	var found bool
	var storage upcloud.Storage
	for _, s := range response.Storages {
		// TODO: should we compare are these strings equal instead ?
		if strings.Contains(strings.ToLower(s.Title), strings.ToLower(storageName)) {
			found = true
			storage = s
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("failed to find storage by name %q", storageName)
	}
	return &storage, nil
}

func (d *driver) waitDesiredState(ctx context.Context, serverUUID, state string) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, d.config.Timeout)
	defer cancel()

	request := &request.WaitForServerStateRequest{
		UUID:         serverUUID,
		DesiredState: state,
	}
	if _, err := d.svc.WaitForServerState(timeoutCtx, request); err != nil {
		return fmt.Errorf("error while waiting for server to change state to %q: %w", state, err)
	}
	return nil
}

func (d *driver) waitUndesiredState(ctx context.Context, serverUUID, state string) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, d.config.Timeout)
	defer cancel()

	request := &request.WaitForServerStateRequest{
		UUID:           serverUUID,
		UndesiredState: state,
	}
	if _, err := d.svc.WaitForServerState(timeoutCtx, request); err != nil {
		return fmt.Errorf("error while waiting for server to change state from %q: %w", state, err)
	}
	return nil
}

func (d *driver) getServerDetails(ctx context.Context, serverUUID string) (*upcloud.ServerDetails, error) {
	response, err := d.svc.GetServerDetails(ctx, &request.GetServerDetailsRequest{
		UUID: serverUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get details for server: %w", err)
	}
	return response, nil
}

// GetServerStorages returns every disk attached to the server, in device order, so that the
// first one is the disk the server was created from. Devices that are not disks (e.g. a boot
// CD-ROM) are skipped.
func (d *driver) GetServerStorages(ctx context.Context, serverUUID string) ([]upcloud.ServerStorageDevice, error) {
	details, err := d.getServerDetails(ctx, serverUUID)
	if err != nil {
		return nil, err
	}

	storages := make([]upcloud.ServerStorageDevice, 0, len(details.StorageDevices))
	for _, s := range details.StorageDevices {
		if s.Type == upcloud.StorageTypeDisk {
			storages = append(storages, s)
		}
	}
	if len(storages) == 0 {
		return nil, fmt.Errorf("failed to find storage type disk for server %q", serverUUID)
	}
	return storages, nil
}

func (d *driver) prepareCreateRequest(opts *ServerOpts) *request.CreateServerRequest {
	title := fmt.Sprintf("packer-%s-%s", DefaultHostname, getNowString())
	plan := opts.ServerPlan
	if plan == "" {
		plan = DefaultPlan
	}

	// Devices keep the configured order, since UpCloud assigns the device addresses in that
	// same order and the server boots from the first one.
	storageDevices := make([]request.CreateServerStorageDevice, 0, len(opts.Storage))
	for _, storage := range opts.Storage {
		deviceNumber := len(storageDevices) + 1
		action := request.CreateServerStorageDeviceActionClone
		if storage.UUID == "" {
			action = request.CreateServerStorageDeviceActionCreate
		}
		storageDevices = append(storageDevices, request.CreateServerStorageDevice{
			Action:  action,
			Storage: storage.UUID,
			Title:   fmt.Sprintf("%s-disk%d", DefaultHostname, deviceNumber),
			Size:    storage.Size,
			Tier:    storage.Tier,
		})
	}

	request := request.CreateServerRequest{
		Title:            title,
		Hostname:         DefaultHostname,
		Zone:             opts.Zone,
		PasswordDelivery: request.PasswordDeliveryNone,
		Plan:             plan,
		StorageDevices:   storageDevices,
		Networking: &request.CreateServerNetworking{
			Interfaces: opts.Networking,
		},
		LoginUser: &request.LoginUser{
			CreatePassword: "no",
			Username:       d.config.SSHUsername,
			SSHKeys:        []string{opts.SSHPublicKey},
		},
	}
	return &request
}

func (d *driver) GetAvailableZones(ctx context.Context) []string {
	zones := make([]string, 0)
	if z, err := d.svc.GetZones(ctx); err == nil {
		for _, zone := range z.Zones {
			zones = append(zones, zone.ID)
		}
	}
	return zones
}

func getNowString() string {
	return time.Now().Format("20060102-150405")
}

func CredentialsFromEnv(username, password, token string) (credentials.Credentials, error) {
	config := credentials.Credentials{
		Username: username,
		Password: password,
		Token:    token,
	}

	if config.Username == "" {
		config.Username = os.Getenv(EnvConfigUsernameLegacy)
	}
	if config.Password == "" {
		config.Password = os.Getenv(EnvConfigPasswordLegacy)
	}

	return credentials.Parse(config) //nolint:wrapcheck // Use the original error from shared credentials package
}
