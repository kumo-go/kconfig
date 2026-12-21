package kconfig

import (
	"reflect"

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
func (m *Manager) LoadEtcd(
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
func (m *Manager) loadConfigFile(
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
func (m *Manager) loadIdentity(
	id identity.Identity,
	observer observe.Observer,
	option observe.Option,
) status.Status {
	if m == nil {
		return status.InvalidArgumentErrorf("config manager is nil")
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

	if observer == nil {
		return status.InvalidArgumentErrorf("observer is nil")
	}

	option.Identity = id
	return m.commitObserver(observer, option, id.Type, false)
}

// LoadLocalFile loads configuration from a local file.
func (m *Manager) LoadLocalFile(path string) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewLocalFileObserver(),
		observe.Option{},
	)
}

// LoadIdentity loads configuration from a local file Identity.
func (m *Manager) LoadIdentity(id identity.Identity) status.Status {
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
func (m *Manager) LoadPeriod(path string) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewPeriodLocalObserver(),
		observe.Option{},
	)
}

// LoadHTTP loads configuration using an HTTP observer.
func (m *Manager) LoadHTTP(path string) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewHTTPObserver(),
		observe.Option{},
	)
}

// LoadRedis loads configuration using a Redis observer.
func (m *Manager) LoadRedis(path string) status.Status {
	return m.loadConfigFile(
		path,
		observe.NewRedisObserver(),
		observe.Option{},
	)
}

// LoadString loads configuration data from a string.
func (m *Manager) LoadString(
	content string,
	configType identity.ConfigType,
) status.Status {
	if m == nil {
		return status.InvalidArgumentErrorf("config manager is nil")
	}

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

	return m.commitObserver(
		observe.NewNoopObserver(content),
		observe.Option{},
		configType,
		false,
	)
}

// commitObserver bootstraps observer and publishes it with the parsed
// configuration. An unchanged text and resolved environment returns
// without replacing the current observer or running triggers.
//
// useObservedType is set for updates whose format comes from the
// configuration already published.
func (m *Manager) commitObserver(
	observer observe.Observer,
	option observe.Option,
	configType identity.ConfigType,
	useObservedType bool,
) status.Status {
	content, st := observer.Bootstrap(option)
	if !st.Ok() {
		return st
	}

	replaced, st := m.commitLoaded(observer, content, configType, useObservedType)
	if !st.Ok() || replaced == nil {
		return st
	}

	// Stop outside loadMu. A running ReceiveItem holds loadMu, and Stop
	// waits for the watch loop that delivers into ReceiveItem.
	return replaced.Stop()
}

func (m *Manager) commitLoaded(
	observer observe.Observer,
	content string,
	configType identity.ConfigType,
	useObservedType bool,
) (observe.Observer, status.Status) {
	// loadMu is held by ReceiveItem until that update leaves the receiving
	// phase, so taking it waits out an in-flight update before this load
	// enters the loading phase.
	m.loadMu.Lock()
	defer func() {
		m.phase = loadPhaseIdle
		m.loadMu.Unlock()
	}()

	m.phase = loadPhaseLoading

	m.mu.Lock()
	unchanged := m.unchangedInput(content, configType, useObservedType)
	m.mu.Unlock()

	if unchanged {
		return nil, status.OkStatus()
	}

	m.mu.Lock()
	loadConf, result, st := m.processLoaded(m.bgName, content, configType, useObservedType)
	m.mu.Unlock()
	if !st.Ok() {
		return nil, st
	}

	if st := observer.ApplyStandard(observe.Item{
		Standard:  observer.Standard(),
		NewConfig: content,
	}); !st.Ok() {
		return nil, st
	}

	m.observeMu.Lock()
	m.mu.Lock()
	previous := m.observer
	m.observer = observer
	m.observing = false
	m.publish(loadConf, result)
	m.mu.Unlock()
	m.observeMu.Unlock()

	if previous == observer {
		return nil, status.OkStatus()
	}

	return previous, status.OkStatus()
}

// unchangedInput reports whether content and the environment overlay
// still match the last published configuration.
//
// mu must be held.
func (m *Manager) unchangedInput(
	content string,
	configType identity.ConfigType,
	useObservedType bool,
) bool {
	if m.observer == nil || m.applied == nil || m.observer.Standard() != content {
		return false
	}

	loadConf, st := m.parseLoaded(m.bgName, content, configType, useObservedType)
	if !st.Ok() {
		return false
	}

	settings, st := loadConf.AllSettings()
	if !st.Ok() {
		return false
	}

	return settingsEqual(settings, m.applied)
}

func cloneSettings(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}

	dst := make(map[string]any, len(src))
	for key, value := range src {
		dst[key] = cloneSetting(value)
	}

	return dst
}

func cloneSetting(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return cloneSettings(typed)
	case []any:
		copied := make([]any, len(typed))
		for i := range typed {
			copied[i] = cloneSetting(typed[i])
		}
		return copied
	default:
		return value
	}
}

func settingsEqual(left, right map[string]any) bool {
	return reflect.DeepEqual(left, right)
}

// LoadStringAutoDetect loads configuration data from a string
// and automatically detects the configuration format.
func (m *Manager) LoadStringAutoDetect(
	content string,
) status.Status {
	return m.LoadString(content, identity.AutoDetectType)
}
