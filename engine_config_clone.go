package kconfig

import (
	"reflect"

	"github.com/kumo-go/status"
)

type configCloneVisit struct {
	typ  reflect.Type
	ptr  uintptr
	kind reflect.Kind
}

func cloneConfigMap(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}

	visited := make(map[configCloneVisit]reflect.Value)
	dst := make(map[string]any, len(src))

	for key, value := range src {
		dst[key] = cloneConfigValueWithVisit(value, visited)
	}

	return dst
}

func cloneConfigValue(value any) any {
	if value == nil {
		return nil
	}

	return cloneConfigValueWithVisit(value, make(map[configCloneVisit]reflect.Value))
}

func cloneConfigValueWithVisit(value any, visited map[configCloneVisit]reflect.Value) any {
	if value == nil {
		return nil
	}

	return cloneConfigReflectValue(reflect.ValueOf(value), visited).Interface()
}

func cloneConfigReflectValue(value reflect.Value, visited map[configCloneVisit]reflect.Value) reflect.Value {
	if !value.IsValid() {
		return value
	}

	switch value.Kind() {
	case reflect.Interface:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}

		result := reflect.New(value.Type()).Elem()
		result.Set(cloneConfigReflectValue(value.Elem(), visited))
		return result

	case reflect.Pointer:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}

		key := configCloneVisit{
			typ:  value.Type(),
			ptr:  value.Pointer(),
			kind: value.Kind(),
		}

		if cloned, ok := visited[key]; ok {
			return cloned
		}

		result := reflect.New(value.Type().Elem())
		visited[key] = result

		result.Elem().Set(cloneConfigReflectValue(value.Elem(), visited))
		return result

	case reflect.Map:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}

		key := configCloneVisit{
			typ:  value.Type(),
			ptr:  uintptr(value.UnsafePointer()),
			kind: value.Kind(),
		}

		if cloned, ok := visited[key]; ok {
			return cloned
		}

		result := reflect.MakeMapWithSize(value.Type(), value.Len())
		visited[key] = result

		iter := value.MapRange()
		for iter.Next() {
			result.SetMapIndex(
				iter.Key(),
				cloneConfigReflectValue(iter.Value(), visited),
			)
		}

		return result

	case reflect.Slice:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}

		key := configCloneVisit{
			typ:  value.Type(),
			ptr:  value.Pointer(),
			kind: value.Kind(),
		}

		if cloned, ok := visited[key]; ok {
			return cloned
		}

		result := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		visited[key] = result

		for i := 0; i < value.Len(); i++ {
			result.Index(i).Set(cloneConfigReflectValue(value.Index(i), visited))
		}

		return result

	case reflect.Array:
		result := reflect.New(value.Type()).Elem()

		for i := 0; i < value.Len(); i++ {
			result.Index(i).Set(cloneConfigReflectValue(value.Index(i), visited))
		}

		return result

	case reflect.Struct:
		result := reflect.New(value.Type()).Elem()
		result.Set(value)

		for i := 0; i < value.NumField(); i++ {
			if !result.Field(i).CanSet() || !value.Field(i).CanInterface() {
				continue
			}

			result.Field(i).Set(
				cloneConfigReflectValue(value.Field(i), visited),
			)
		}

		return result

	default:
		return value
	}
}

// CloneEnvSettings copies environment variable settings from src.
func (c *engineConfig) CloneEnvSettings(src ConfigCore) status.Status {
	c.mu.Lock()
	defer c.mu.Unlock()

	if st := c.rejectIfImmutable(GConfigOption); !st.Ok() {
		return st
	}

	source, ok := src.(*engineConfig)
	if !ok || source == nil {
		return status.OkStatus()
	}

	c.v.CloneEnvSettings(source.v)
	return status.OkStatus()
}
