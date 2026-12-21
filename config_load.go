package kconfig

import (
	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/observe"
	"github.com/kumo-go/status"
)

// LoadLocalFile loads a configuration using the default manager.
func LoadLocalFile(path string) status.Status {
	return GConfig.LoadLocalFile(path)
}

// LoadIdentity loads a configuration Identity using the default manager.
func LoadIdentity(id identity.Identity) status.Status {
	return GConfig.LoadIdentity(id)
}

// LoadEtcd loads configuration using an Etcd observer.
func (m *Config) LoadEtcd(
	path string,
	endpoints []identity.Uri,
) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewEtcdObserver(),
		observe.Option{
			EndPoints: endpoints,
		},
	)
}

// loadConfigFile resolves the configuration identity from a path,
// then delegates the loading process to loadIdentity.
func (m *Config) loadConfigFile(
	path string,
	observer observe.Observer,
	option observe.Option,
) status.Status {
	if m == nil {
		return status.InvalidArgumentErrorf("config manager is nil")
	}

	if path == "" {
		return status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}

	id, err := identity.NewIdentity(path)
	if err != nil {
		return status.InvalidArgumentWrap(
			"invalid configuration identity",
			err,
		)
	}

	return m.loadIdentity(*id, observer, option)
}

// loadIdentity performs the complete configuration loading process
// using an already resolved Identity and the supplied Observer.
func (m *Config) loadIdentity(
	id identity.Identity,
	observer observe.Observer,
	option observe.Option,
) status.Status {
	if m == nil {
		return status.InvalidArgumentErrorf("config manager is nil")
	}

	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	if m.bgName == "" {
		return status.FailedPreconditionErrorf(
			"background configuration name is empty",
		)
	}

	if m.onlineName == "" {
		return status.FailedPreconditionErrorf(
			"online configuration name is empty",
		)
	}

	if observer == nil {
		return status.InvalidArgumentErrorf("observer is nil")
	}

	if m.Creator == nil {
		return status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

	m.observeMu.Lock()
	defer m.observeMu.Unlock()

	if m.observer != nil {
		return status.FailedPreconditionErrorf(
			"observer has already been set",
		)
	}

	// Pass the resolved Identity to the Observer.
	option.Identity = id

	content, st := observer.Bootstrap(option)
	if !st.Ok() {
		return st
	}

	// Create the observed configuration using the background name.
	loadConf := m.Creator(m.bgName)
	if loadConf == nil {
		return status.InternalErrorf(
			"config creator returned nil",
		)
	}

	// Copy environment variable settings from the background configuration.
	loadConf.CloneEnvSettings(m.bgConfig)

	if st := loadConf.LoadString(content, id.Type); !st.Ok() {
		return st
	}

	// Apply the existing trigger processing.
	m.mu.Lock()
	defer m.mu.Unlock()

	var result ConfigCore

	if m.onlineConfig == nil {
		result, st = m.OnLoad(loadConf)
	} else {
		result, st = m.OnChange(loadConf)
	}

	if !st.Ok() {
		return st
	}

	if result == nil {
		return status.InternalErrorf(
			"configuration processing returned nil",
		)
	}

	// Commit the initial configuration to the Observer.
	st = observer.ApplyStandard(observe.Item{
		Standard:  observer.Standard(),
		NewConfig: content,
	})
	if !st.Ok() {
		return st
	}

	// Publish the successfully initialized configuration and Observer.
	m.observedConfig = loadConf
	m.onlineConfig = result
	m.observer = observer

	return status.OkStatus()
}

// LoadLocalFile loads configuration from a local file.
func (m *Config) LoadLocalFile(path string) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewLocalFileObserver(),
		observe.Option{},
	)
}

// LoadIdentity loads configuration from a local file Identity.
func (m *Config) LoadIdentity(id identity.Identity) status.Status {
	if id.Url.Type != identity.LocalFileType {
		return status.InvalidArgumentErrorf(
			"identity is not a local file",
		)
	}

	path := id.Url.LocalPath()
	if path == "" {
		return status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}

	return m.loadIdentity(
		id,
		observe.NewLocalFileObserver(),
		observe.Option{},
	)
}

// LoadPeriod loads configuration using a periodic observer.
func (m *Config) LoadPeriod(path string) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewPeriodLocalObserver(),
		observe.Option{},
	)
}

// LoadHTTP loads configuration using an HTTP observer.
func (m *Config) LoadHTTP(path string) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewHTTPObserver(),
		observe.Option{},
	)
}

// LoadRedis loads configuration using a Redis observer.
func (m *Config) LoadRedis(path string) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewRedisObserver(),
		observe.Option{},
	)
}

// LoadString loads configuration data from a string.
func (m *Config) LoadString(
	content string,
	configType identity.ConfigType,
) status.Status {
	if m == nil {
		return status.InvalidArgumentErrorf("config manager is nil")
	}

	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	if m.Creator == nil {
		return status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

	if m.bgName == "" {
		return status.FailedPreconditionErrorf(
			"background configuration name is empty",
		)
	}

	if m.onlineName == "" {
		return status.FailedPreconditionErrorf(
			"online configuration name is empty",
		)
	}

	loadConf := m.Creator(m.bgName)
	if loadConf == nil {
		return status.InternalErrorf(
			"config creator returned nil",
		)
	}

	// Copy environment variable settings from the background configuration.
	loadConf.CloneEnvSettings(m.bgConfig)

	if st := loadConf.LoadString(content, configType); !st.Ok() {
		return st
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	var (
		result ConfigCore
		st     status.Status
	)

	if m.onlineConfig == nil {
		result, st = m.OnLoad(loadConf)
	} else {
		result, st = m.OnChange(loadConf)
	}

	if !st.Ok() {
		return st
	}

	if result == nil {
		return status.InternalErrorf(
			"configuration processing returned nil",
		)
	}

	m.observedConfig = loadConf
	m.onlineConfig = result

	return status.OkStatus()
}

// LoadStringAutoDetect loads configuration data from a string
// and automatically detects the configuration format.
func (m *Config) LoadStringAutoDetect(
	content string,
) status.Status {
	return m.LoadString(content, identity.AutoDetectType)
}
