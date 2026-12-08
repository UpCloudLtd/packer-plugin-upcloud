//go:generate packer-sdc mapstructure-to-hcl2 -type Config,NetworkInterface,IPAddress,Storage
//go:generate packer-sdc struct-markdown
package upcloud

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/packer-plugin-sdk/common"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	"github.com/hashicorp/packer-plugin-sdk/template/interpolate"

	"github.com/UpCloudLtd/packer-plugin-upcloud/internal/driver"
	"github.com/UpCloudLtd/upcloud-go-api/v8/upcloud"
)

type InterfaceType string

const (
	DefaultTemplatePrefix                 = "custom-image"
	DefaultTitlePrefix                    = "packer-build"
	DefaultSSHUsername                    = "root"
	DefaultCommunicator                   = "ssh"
	DefaultStorageSize                    = 25
	DefaultTimeout                        = 20 * time.Minute
	DefaultStorageTier                    = upcloud.StorageTierMaxIOPS
	InterfaceTypePublic     InterfaceType = upcloud.IPAddressAccessPublic
	InterfaceTypeUtility    InterfaceType = upcloud.IPAddressAccessUtility
	InterfaceTypePrivate    InterfaceType = upcloud.IPAddressAccessPrivate
	MaxTemplateNameLength                 = 40
	MaxTemplatePrefixLength               = 40

	// ArtifactTemplate produces a storage template, which can only be cloned inside the zone it
	// was created in.
	ArtifactTemplate = "template"
	// ArtifactStorage produces a detached regular storage, which can be cloned into any zone.
	ArtifactStorage = "storage"
	// ArtifactNone produces nothing, e.g. for a disk that only exists to support the build.
	ArtifactNone    = "none"
	DefaultArtifact = ArtifactTemplate
)

// for config type conversion.
type NetworkInterface struct {
	// List of IP Addresses
	IPAddresses []IPAddress `mapstructure:"ip_addresses"`

	// Network type (e.g. public, utility, private)
	Type InterfaceType `mapstructure:"type"`

	// Network UUID when connecting private network
	Network string `mapstructure:"network,omitempty"`
}

// Storage describes a storage device to create or clone onto the builder server.
type Storage struct {
	// The UUID of the storage you want to clone. Omit it to create an empty storage.
	UUID string `mapstructure:"uuid"`

	// The storage size in gigabytes. Required for an empty storage; otherwise defaults to
	// the size of the source storage. A cloned storage can only be grown, never shrunk.
	Size int `mapstructure:"size"`

	// The storage tier to use. Available options are `maxiops`, `archive`, and `standard`.
	// Defaults to `maxiops`.
	Tier string `mapstructure:"tier"`

	// The title to give the artifact created out of this disk. It cannot be used in conjunction
	// with `title_prefix`.
	Title string `mapstructure:"title"`

	// The prefix to use for the title of the artifact created out of this disk. The title will be
	// the prefix followed by a timestamp. Defaults to `packer-build` when a single storage is defined,
	// and to `packer-build-diskN` otherwise, where `N` is the position of the storage.
	// You can use this option to easily differentiate between different artifacts.
	TitlePrefix string `mapstructure:"title_prefix"`

	// Labels to configure for the artifact created out of this disk, be it a template or a
	// storage.
	Labels map[string]string `mapstructure:"labels"`

	// What the build produces out of this disk of the builder server. Available options are
	// `template`, `storage` and `none`. Defaults to `template`.
	//
	// A `template` is a storage of type template, ready to be used as the source of a new
	// server. Templates can only be cloned within a zone. A `storage` is a detached regular
	// storage, which can be cloned into any zone, at the cost of not being usable as a server
	// template directly. Use `storage` when a single set of artifacts has to serve servers in
	// several zones, instead of a per-zone template set built with `clone_zones`, which only
	// applies to disks with the `template` artifact. With `none`, nothing is created out of
	// the disk, so at least one of the disks must have another artifact.
	Artifact string `mapstructure:"artifact"`
}

type IPAddress struct {
	// Default IP address. When set to `true` SSH communicator will connect to this IP after boot.
	Default bool `mapstructure:"default"`

	// IP address family (IPv4 or IPv6)
	Family string `mapstructure:"family"`

	// IP address. Note that at the moment using floating IPs is not supported.
	Address string `mapstructure:"address,omitempty"`
}

type Config struct {
	common.PackerConfig `mapstructure:",squash"`
	Comm                communicator.Config `mapstructure:",squash"`

	// The username to use when interfacing with the UpCloud API.
	Username string `mapstructure:"username"`

	// The password to use when interfacing with the UpCloud API.
	Password string `mapstructure:"password"`

	// The API token to use when interfacing with the UpCloud API. This is mutually exclusive with username and password.
	Token string `mapstructure:"token"`

	// The zone in which the server and template should be created (e.g. nl-ams1).
	Zone string `mapstructure:"zone" required:"true"`

	// Server plan to use for the builder server. Defaults to `1xCPU-2GB`.
	ServerPlan string `mapstructure:"server_plan"`

	// The UUID of the storage you want to use as a template when creating the server.
	//
	// Optionally use `storage_name` parameter to find matching storage.
	//
	// Deprecated: use a `storage` block instead. Cannot be used together with `storage` blocks.
	StorageUUID string `mapstructure:"storage_uuid"`

	// The name of the storage that will be used to find the first matching storage in the list of existing templates.
	//
	// Note that `storage_uuid` parameter has higher priority. You should use either `storage_uuid` or `storage_name` for not strict matching (e.g "ubuntu server 24.04").
	//
	// Deprecated: use a `storage` block instead. Cannot be used together with `storage` blocks.
	StorageName string `mapstructure:"storage_name"`

	// The prefix to use for the generated template title. Defaults to `custom-image`.
	// You can use this option to easily differentiate between different templates.
	//
	// Deprecated: use the `title_prefix` option of a `storage` block instead. Cannot be used together with `storage` blocks.
	TemplatePrefix string `mapstructure:"template_prefix"`

	// Similarly to `template_prefix`, but this will allow you to set the full template name and not just the prefix.
	// Defaults to an empty string, meaning the name will be the storage title.
	// You can use this option to easily differentiate between different templates.
	// It cannot be used in conjunction with the prefix setting.
	//
	// Deprecated: use the `title` option of a `storage` block instead. Cannot be used together with `storage` blocks.
	TemplateName string `mapstructure:"template_name"`

	// Labels to configure for the template.
	//
	// Deprecated: use the `labels` option of a `storage` block instead. Cannot be used together with `storage` blocks.
	TemplateLabels map[string]string `mapstructure:"template_labels"`

	// The storage size in gigabytes. Defaults to `25`.
	// Changing this value is useful if you aim to build a template for larger server configurations where the preconfigured server disk is larger than 25 GB.
	// The operating system disk can also be later extended if needed. Note that Windows templates require large storage size, than default 25 Gb.
	//
	// Deprecated: use the `size` option of a `storage` block instead.
	StorageSize int `mapstructure:"storage_size"`

	// The storage tier to use. Available options are `maxiops`, `archive`, and `standard`. Defaults to `maxiops`.
	// For most production workloads, MaxIOPS is recommended for best performance.
	//
	// Deprecated: use the `tier` option of a `storage` block instead.
	StorageTier string `mapstructure:"storage_tier"`

	// The storages to create or clone onto the builder server, one `storage` block per disk.
	// Disks are attached in the order given, so the first block is the disk the server boots
	// from. An empty boot disk has no operating system and cannot normally be used to connect
	// to the server.
	//
	// An artifact is created for every disk of the builder server, so this also controls how
	// many artifacts the build produces. Use several blocks to build artifacts for a
	// multi-disk server, e.g. one whose data volume lives on a separate disk.
	//
	// When omitted, the deprecated `storage_uuid`/`storage_name`, `storage_size`, `storage_tier`,
	// `template_name`, `template_prefix` and `template_labels` options describe the single storage to clone. They
	// cannot be combined with `storage` blocks.
	Storage []Storage `mapstructure:"storage"`

	// The amount of time to wait for resource state changes. Defaults to `20m`.
	Timeout time.Duration `mapstructure:"state_timeout_duration"`

	// The amount of time to wait after booting the server. Defaults to '0s'
	BootWait time.Duration `mapstructure:"boot_wait"`

	// The array of extra zones (locations) where created templates should be cloned. Only applies
	// to the storages with the `template` artifact.
	//
	// Note that default `state_timeout_duration` is not enough for cloning, better to increase a value depending on storage size.
	CloneZones []string `mapstructure:"clone_zones"`

	// The array of network interfaces to request during the creation of the server for building the packer image.
	NetworkInterfaces []NetworkInterface `mapstructure:"network_interfaces"`

	// Path to SSH Private Key that will be used for provisioning and stored in the template.
	SSHPrivateKeyPath string `mapstructure:"ssh_private_key_path"`

	// Path to SSH Public Key that will be used for provisioning.
	SSHPublicKeyPath string `mapstructure:"ssh_public_key_path"`

	// legacyStorage is set when the storage was built from the deprecated single-storage options
	legacyStorage bool

	ctx interpolate.Context
}

// DefaultIPaddress returns default IP address and its type (public,private,utility).
func (c *Config) DefaultIPaddress() (*IPAddress, InterfaceType) {
	for _, iface := range c.NetworkInterfaces {
		for _, addr := range iface.IPAddresses {
			if addr.Default {
				return &addr, iface.Type
			}
		}
	}
	return nil, ""
}

func (c *Config) Prepare(raws ...interface{}) ([]string, error) {
	err := config.Decode(c, &config.DecodeOpts{
		Interpolate:        true,
		InterpolateContext: &c.ctx,
	}, raws...)
	if err != nil {
		return nil, fmt.Errorf("failed to decode configuration: %w", err)
	}

	err = c.SetEnv()
	if err != nil {
		return nil, err
	}

	if errs := c.validateDeprecatedStorage(); errs != nil {
		return nil, errs
	}

	c.SetDefaults()

	if errs := c.validate(); errs != nil && len(errs.Errors) > 0 {
		return nil, errs
	}

	return nil, nil
}

// setDefaults sets default values for configuration fields.
func (c *Config) SetDefaults() {
	// the deprecated template title options are used as the defaults of the single storage only
	if len(c.Storage) == 0 && c.TemplatePrefix == "" && len(c.TemplateName) == 0 {
		c.TemplatePrefix = DefaultTemplatePrefix
	}

	if c.StorageSize == 0 {
		c.StorageSize = DefaultStorageSize
	}

	if c.StorageTier == "" {
		c.StorageTier = DefaultStorageTier
	}

	// Deprecated single-storage configuration: it describes the disk the server boots from, so
	// it becomes the first storage. Kept so that existing templates keep working unchanged.
	if len(c.Storage) == 0 && (c.StorageUUID != "" || c.StorageName != "") {
		c.legacyStorage = true
		c.Storage = []Storage{{
			UUID:        c.StorageUUID,
			Size:        c.StorageSize,
			Tier:        c.StorageTier,
			Title:       c.TemplateName,
			TitlePrefix: c.TemplatePrefix,
			Labels:      c.TemplateLabels,
		}}
	}

	for i := range c.Storage {
		if c.Storage[i].Tier == "" {
			c.Storage[i].Tier = DefaultStorageTier
		}
		if c.Storage[i].Title == "" && c.Storage[i].TitlePrefix == "" {
			c.Storage[i].TitlePrefix = defaultTitlePrefix(i, len(c.Storage))
		}
		if c.Storage[i].Artifact == "" {
			c.Storage[i].Artifact = DefaultArtifact
		}
	}

	if c.Timeout == 0 {
		c.Timeout = DefaultTimeout
	}

	if c.Comm.Type == "" {
		c.Comm.Type = DefaultCommunicator
	}

	if c.Comm.Type == "ssh" && c.Comm.SSHUsername == "" {
		c.Comm.SSHUsername = DefaultSSHUsername
	}
}

// defaultTitlePrefix returns the default title prefix of the storage at the given index. It is
// only used with 'storage' blocks; the deprecated single-storage options default to
// DefaultTemplatePrefix. Unless
// there is only one storage, the prefix gets a "-diskN" suffix, since artifacts created from the
// same server would otherwise be indistinguishable.
func defaultTitlePrefix(index, storageCount int) string {
	if storageCount == 1 {
		return DefaultTitlePrefix
	}
	return fmt.Sprintf("%s-disk%d", DefaultTitlePrefix, index+1)
}

// validate validates the configuration and returns any errors.
func (c *Config) validate() *packer.MultiError {
	var errs *packer.MultiError
	if es := c.Comm.Prepare(&c.ctx); len(es) > 0 {
		errs = packer.MultiErrorAppend(errs, es...)
	}

	// Validate required fields
	if c.Zone == "" {
		errs = packer.MultiErrorAppend(
			errs, errors.New("'zone' must be specified"),
		)
	}

	if len(c.Storage) == 0 {
		errs = packer.MultiErrorAppend(
			errs, errors.New("at least one 'storage' block must be specified"),
		)
	}

	// Validate template configuration
	if templateErrs := c.validateTemplate(); templateErrs != nil {
		errs = packer.MultiErrorAppend(errs, templateErrs.Errors...)
	}

	// Validate network interfaces
	if networkErrs := c.validateNetworkInterfaces(); networkErrs != nil {
		errs = packer.MultiErrorAppend(errs, networkErrs.Errors...)
	}

	// Validate storage devices
	if storageErrs := c.validateStorage(); storageErrs != nil {
		errs = packer.MultiErrorAppend(errs, storageErrs.Errors...)
	}

	if len(c.CloneZones) > 0 && !c.hasArtifact(ArtifactTemplate) {
		errs = packer.MultiErrorAppend(
			errs, fmt.Errorf("'clone_zones' requires at least one storage with %q artifact, since a storage with %q artifact can be cloned into any zone", ArtifactTemplate, ArtifactStorage),
		)
	}

	return errs
}

// validateTemplate checks template configuration.
func (c *Config) validateTemplate() *packer.MultiError {
	var errs *packer.MultiError

	if len(c.TemplatePrefix) > MaxTemplatePrefixLength {
		errs = packer.MultiErrorAppend(
			errs, errors.New("'template_prefix' must be 0-40 characters"),
		)
	}

	if len(c.TemplateName) > MaxTemplateNameLength {
		errs = packer.MultiErrorAppend(
			errs, errors.New("'template_name' is limited to 40 characters"),
		)
	}

	if len(c.TemplatePrefix) > 0 && len(c.TemplateName) > 0 {
		errs = packer.MultiErrorAppend(
			errs, errors.New("you can either use 'template_prefix' or 'template_name' in your configuration"),
		)
	}

	return errs
}

// get params from environment.
func (c *Config) SetEnv() error {
	creds, err := driver.CredentialsFromEnv(c.Username, c.Password, c.Token)
	if err != nil {
		return err //nolint:wrapcheck // Use the original error from the shared credentials package
	}

	c.Username = creds.Username
	c.Password = creds.Password
	c.Token = creds.Token
	return nil
}

// validateDeprecatedStorage rejects configurations that mix the deprecated single-storage options
// with 'storage' blocks. It has to run before the defaults are set, as they fill in some of the
// deprecated options.
func (c *Config) validateDeprecatedStorage() *packer.MultiError {
	if len(c.Storage) == 0 {
		return nil
	}

	var errs *packer.MultiError
	for _, option := range []struct {
		name string
		set  bool
	}{
		{"storage_uuid", c.StorageUUID != ""},
		{"storage_name", c.StorageName != ""},
		{"storage_size", c.StorageSize != 0},
		{"storage_tier", c.StorageTier != ""},
		{"template_name", c.TemplateName != ""},
		{"template_prefix", c.TemplatePrefix != ""},
		{"template_labels", len(c.TemplateLabels) > 0},
	} {
		if option.set {
			errs = packer.MultiErrorAppend(errs, fmt.Errorf("deprecated '%s' cannot be used together with 'storage' blocks", option.name))
		}
	}

	return errs
}

// hasArtifact returns true if any of the storages is configured to produce the given artifact.
func (c *Config) hasArtifact(artifact string) bool {
	for _, storage := range c.Storage {
		if storage.Artifact == artifact {
			return true
		}
	}
	return false
}

// validateStorageTitle checks the title configuration of a storage.
func validateStorageTitle(index int, storage Storage) *packer.MultiError {
	var errs *packer.MultiError

	if storage.Title != "" && storage.TitlePrefix != "" {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("storage %d: you can either use 'title_prefix' or 'title'", index))
	}

	return errs
}

// validateStorage checks storage device configuration.
func (c *Config) validateStorage() *packer.MultiError {
	var errs *packer.MultiError
	producesArtifact := false

	for i, storage := range c.Storage {
		if storage.UUID != "" {
			if _, err := uuid.Parse(storage.UUID); err != nil {
				errs = packer.MultiErrorAppend(errs, fmt.Errorf("storage %d: invalid storage UUID '%s'", i, storage.UUID))
			}
		} else if storage.Size == 0 {
			errs = packer.MultiErrorAppend(errs, fmt.Errorf("storage %d: 'size' must be specified for an empty storage", i))
		}

		if storage.Size < 0 {
			errs = packer.MultiErrorAppend(errs, fmt.Errorf("storage %d: 'size' must not be negative", i))
		}

		// the deprecated options that the storage was built from are validated as such
		if titleErrs := validateStorageTitle(i, storage); !c.legacyStorage && titleErrs != nil {
			errs = packer.MultiErrorAppend(errs, titleErrs.Errors...)
		}

		switch storage.Artifact {
		case ArtifactTemplate, ArtifactStorage:
			producesArtifact = true
		case ArtifactNone:
		default:
			errs = packer.MultiErrorAppend(errs, fmt.Errorf("storage %d: 'artifact' must be one of %q, %q or %q, got %q", i, ArtifactTemplate, ArtifactStorage, ArtifactNone, storage.Artifact))
		}
	}

	if len(c.Storage) > 0 && !producesArtifact && errs == nil {
		errs = packer.MultiErrorAppend(errs, fmt.Errorf("at least one 'storage' block must have 'artifact' other than %q", ArtifactNone))
	}

	return errs
}

// validateNetworkInterfaces checks network interface configuration.
func (c *Config) validateNetworkInterfaces() *packer.MultiError {
	var errs *packer.MultiError

	for i, iface := range c.NetworkInterfaces {
		// Validate interface type
		switch iface.Type {
		case InterfaceTypePublic, InterfaceTypePrivate, InterfaceTypeUtility:
			// valid
		default:
			errs = packer.MultiErrorAppend(errs, fmt.Errorf("network interface %d has invalid type: %s", i, iface.Type))
		}

		// Validate network UUID for private networks
		if iface.Type == InterfaceTypePrivate {
			if iface.Network == "" {
				errs = packer.MultiErrorAppend(errs, fmt.Errorf("network interface %d: private network requires network UUID", i))
			} else if _, err := uuid.Parse(iface.Network); err != nil {
				errs = packer.MultiErrorAppend(errs, fmt.Errorf("network interface %d: invalid network UUID '%s'", i, iface.Network))
			}
		}

		// Validate IP addresses
		for j, ip := range iface.IPAddresses {
			if ip.Family != upcloud.IPAddressFamilyIPv4 && ip.Family != upcloud.IPAddressFamilyIPv6 {
				errs = packer.MultiErrorAppend(errs, fmt.Errorf("network interface %d, IP %d: invalid IP family '%s'", i, j, ip.Family))
			}

			if ip.Address == "" {
				continue
			}

			parsedIP := net.ParseIP(ip.Address)
			if parsedIP == nil {
				errs = packer.MultiErrorAppend(errs, fmt.Errorf("network interface %d, IP %d: invalid IP address '%s'", i, j, ip.Address))
				continue
			}

			isIPv4 := parsedIP.To4() != nil
			switch ip.Family {
			case upcloud.IPAddressFamilyIPv4:
				if !isIPv4 {
					errs = packer.MultiErrorAppend(errs, fmt.Errorf("network interface %d, IP %d: IP family is IPv4 but address is IPv6", i, j))
				}
			case upcloud.IPAddressFamilyIPv6:
				if isIPv4 {
					errs = packer.MultiErrorAppend(errs, fmt.Errorf("network interface %d, IP %d: IP family is IPv6 but address is IPv4", i, j))
				}
			}
		}
	}

	return errs
}
