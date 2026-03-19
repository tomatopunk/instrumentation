package global

import (
	"math"
	"reflect"
)

// 以下为 Value 的 numeric 字段与 bool/int64/float64 的互转（存于 uint64）。

func boolToRaw(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}

func rawToBool(u uint64) bool {
	return u != 0
}

func int64ToRaw(v int64) uint64 {
	return uint64(v)
}

func rawToInt64(u uint64) int64 {
	return int64(u)
}

func float64ToRaw(v float64) uint64 {
	return math.Float64bits(v)
}

func rawToFloat64(u uint64) float64 {
	return math.Float64frombits(u)
}

// AsBoolSlice 从 any 得到 []bool，支持 []bool 或 reflect.Array（元素为 bool）。
func AsBoolSlice(v any) []bool {
	if v == nil {
		return nil
	}
	if b, ok := v.([]bool); ok {
		return b
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Type().Elem().Kind() != reflect.Bool {
			return nil
		}
		cpy := make([]bool, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			cpy[i] = rv.Index(i).Bool()
		}
		return cpy
	}
	return nil
}

// AsInt64Slice 从 any 得到 []int64，支持 []int64 或 reflect.Array（元素为 int64）。
func AsInt64Slice(v any) []int64 {
	if v == nil {
		return nil
	}
	if s, ok := v.([]int64); ok {
		return s
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Len() == 0 {
			return nil
		}
		el := rv.Type().Elem()
		if el.Kind() != reflect.Int64 && el.Kind() != reflect.Int {
			return nil
		}
		cpy := make([]int64, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			cpy[i] = rv.Index(i).Int()
		}
		return cpy
	}
	return nil
}

// AsFloat64Slice 从 any 得到 []float64，支持 []float64 或 reflect.Array（元素为 float64）。
func AsFloat64Slice(v any) []float64 {
	if v == nil {
		return nil
	}
	if s, ok := v.([]float64); ok {
		return s
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Type().Elem().Kind() != reflect.Float64 {
			return nil
		}
		cpy := make([]float64, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			cpy[i] = rv.Index(i).Float()
		}
		return cpy
	}
	return nil
}

// AsStringSlice 从 any 得到 []string，支持 []string 或 reflect.Array（元素为 string）。
func AsStringSlice(v any) []string {
	if v == nil {
		return nil
	}
	if s, ok := v.([]string); ok {
		return s
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Type().Elem().Kind() != reflect.String {
			return nil
		}
		cpy := make([]string, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			cpy[i] = rv.Index(i).String()
		}
		return cpy
	}
	return nil
}
