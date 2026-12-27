// Copyright (C) 2026
// SPDX-License-Identifier: Apache-2.0

package driver

import (
	"math"
	"testing"

	"github.com/edgexfoundry/device-sdk-go/v4/pkg/models"
	"github.com/edgexfoundry/go-mod-core-contracts/v4/common"
	"github.com/gopcua/opcua/ua"
	"github.com/stretchr/testify/require"
)

func TestNewResultOPCUAArray(t *testing.T) {
	tests := []struct {
		name     string
		typeName string
		input    interface{}
		want     interface{}
	}{
		{"bool", common.ValueTypeBoolArray, []bool{false, true}, []bool{false, true}},
		{"string", common.ValueTypeStringArray, []string{"", "hello"}, []string{"", "hello"}},
		{"byte", common.ValueTypeUint8Array, ua.ByteArray{0, 255}, []uint8{0, 255}},
		{"sbyte", common.ValueTypeInt8Array, []int8{-128, 127}, []int8{-128, 127}},
		{"int16", common.ValueTypeInt16Array, []int16{-32768, 32767}, []int16{-32768, 32767}},
		{"int32", common.ValueTypeInt32Array, []int32{-1, 123}, []int32{-1, 123}},
		{"int64", common.ValueTypeInt64Array, []int64{-1, 123}, []int64{-1, 123}},
		{"uint16", common.ValueTypeUint16Array, []uint16{0, 65535}, []uint16{0, 65535}},
		{"uint32", common.ValueTypeUint32Array, []uint32{0, 123}, []uint32{0, 123}},
		{"uint64", common.ValueTypeUint64Array, []uint64{0, math.MaxUint64}, []uint64{0, math.MaxUint64}},
		{"float32", common.ValueTypeFloat32Array, []float32{0, 1.5}, []float32{0, 1.5}},
		{"float64", common.ValueTypeFloat64Array, []float64{-2.5, 1.5}, []float64{-2.5, 1.5}},
		{"empty", common.ValueTypeBoolArray, []bool{}, []bool{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Exercise the actual OPC UA variant representation returned by Value().
			variant, err := ua.NewVariant(tt.input)
			require.NoError(t, err)
			encoded, err := variant.Encode()
			require.NoError(t, err)
			var decoded ua.Variant
			_, err = decoded.Decode(encoded)
			require.NoError(t, err)
			req := models.CommandRequest{DeviceResourceName: "array", Type: tt.typeName}
			result, err := newResult(req, decoded.Value())
			require.NoError(t, err)
			require.Equal(t, tt.typeName, result.Type)
			require.Equal(t, tt.want, result.Value)
			require.NotZero(t, result.Origin)
		})
	}
}

func TestNewResultRejectsInvalidArrays(t *testing.T) {
	for _, tt := range []struct {
		name     string
		typeName string
		value    interface{}
	}{
		{"nil", common.ValueTypeBoolArray, nil},
		{"scalar", common.ValueTypeBoolArray, true},
		{"wrong element type", common.ValueTypeBoolArray, []int32{1}},
		{"wrong width", common.ValueTypeInt16Array, []int32{1}},
		{"matrix", common.ValueTypeBoolArray, [][]bool{{true}}},
		{"nan", common.ValueTypeFloat32Array, []float32{float32(math.NaN())}},
		{"infinity", common.ValueTypeFloat64Array, []float64{math.Inf(1)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newResult(models.CommandRequest{Type: tt.typeName}, tt.value)
			require.Error(t, err)
		})
	}
}
