package properties

import (
	"bytes"
	"encoding"
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/randr79/go-easysmarter/internal/tlv"
)

func StructOf[T any](tlvs []tlv.TLV) (*T, error) {
	val, err := newComposite(reflect.TypeFor[T](), tlvs)
	if err != nil {
		return nil, err
	}
	if !val.CanInterface() {
		return nil, fmt.Errorf("cannot interface %v", val.Type())
	}
	result, ok := reflect.TypeAssert[T](val)
	if !ok {
		return nil, fmt.Errorf("cannot convert %v", val.Type())
	}
	return &result, nil
}

func newComposite(typ reflect.Type, tlvs []tlv.TLV) (reflect.Value, error) {
	if typ.Kind() == reflect.Pointer {
		outer := reflect.New(typ)
		inner, err := newComposite(typ.Elem(), tlvs)
		if err != nil {
			return reflect.Value{}, err
		}
		outer.Elem().Set(inner)
		return outer, nil
	}
	if typ.Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("composites need to be structs, got %s", typ.Kind())
	}

	val, remainder, err := makeStruct(typ, tlvs)
	if err != nil {
		return val, err
	}
	if len(remainder) != 0 {
		ids := make([]string, 0, len(remainder))
		for _, item := range remainder {
			ids = append(ids, fmt.Sprintf("#%d", item.Type))
		}
		return val, fmt.Errorf("%d TLVs not assigned (%s)", len(remainder), strings.Join(ids, ","))
	}
	return val, nil
}

func makeStruct(typ reflect.Type, tlvs []tlv.TLV) (reflect.Value, []tlv.TLV, error) {
	val := reflect.New(typ).Elem()
	var errs []error
	for field := range typ.Fields() {
		tlvID := field.Tag.Get("tlv")
		if tlvID != "" {
			id, err := strconv.ParseUint(tlvID, 10, 16)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", field.Name, err))
				continue
			}
			fieldValue, remainder, err := makeValues(field.Type, uint16(id), tlvs)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", field.Name, err))
				continue
			}
			tlvs = remainder
			val.FieldByIndex(field.Index).Set(fieldValue)
			continue
		}
		if field.Type.Kind() != reflect.Struct {
			continue
		}
		fieldValue, remainder, err := makeStruct(field.Type, tlvs)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		tlvs = remainder
		val.FieldByIndex(field.Index).Set(fieldValue)
	}
	return val, tlvs, errors.Join(errs...)
}

func makeValues(typ reflect.Type, id uint16, tlvs []tlv.TLV) (reflect.Value, []tlv.TLV, error) {
	var want, remaining []tlv.TLV
	for _, item := range tlvs {
		if item.Type == id {
			want = append(want, item)
		} else {
			remaining = append(remaining, item)
		}
	}

	if reflect.PointerTo(typ).Implements(reflect.TypeFor[encoding.BinaryUnmarshaler]()) && len(want) == 1 {
		value, err := makeVal(typ, want[0].Value)
		return value, remaining, err
	}
	if typ.Kind() == reflect.Slice && typ.Elem().Kind() == reflect.Uint8 && len(want) == 1 {
		result := reflect.New(typ).Elem()
		result.SetBytes(want[0].Value)
		return result, remaining, nil
	}
	if typ.Kind() == reflect.Slice {
		result := reflect.MakeSlice(typ, len(want), len(want))
		for index, item := range want {
			value, err := makeVal(typ.Elem(), item.Value)
			if err != nil {
				return result, tlvs, err
			}
			result.Index(index).Set(value)
		}
		return result, remaining, nil
	}
	if len(want) > 1 {
		return reflect.New(typ).Elem(), tlvs, fmt.Errorf("multiple TLVs (%d) for non-slice field", len(want))
	}
	if len(want) == 0 {
		return reflect.New(typ).Elem(), tlvs, nil
	}
	value, err := makeVal(typ, want[0].Value)
	return value, remaining, err
}

func unmarshalBinary(typ reflect.Type, data []byte) (reflect.Value, error) {
	value := reflect.New(typ)
	unmarshaler, ok := value.Interface().(encoding.BinaryUnmarshaler)
	if !ok {
		return value.Elem(), fmt.Errorf("%s does not implement encoding.BinaryUnmarshaler", typ)
	}
	err := unmarshaler.UnmarshalBinary(data)
	return value.Elem(), err
}

func makeVal(typ reflect.Type, data []byte) (reflect.Value, error) {
	if reflect.PointerTo(typ).Implements(reflect.TypeFor[encoding.BinaryUnmarshaler]()) {
		return unmarshalBinary(typ, data)
	}
	if typ.Kind() == reflect.String {
		value := reflect.New(typ).Elem()
		value.SetString(string(bytes.SplitN(data, []byte{0}, 2)[0]))
		return value, nil
	}
	if typ.Kind() == reflect.Slice {
		value := reflect.MakeSlice(typ, 0, 0)
		for len(data) > 0 {
			item := reflect.New(typ.Elem())
			used, err := binary.Decode(data, binary.BigEndian, item.Interface())
			if err != nil {
				return reflect.MakeSlice(typ, 0, 0), err
			}
			value = reflect.Append(value, item.Elem())
			data = data[used:]
		}
		return value, nil
	}

	value := reflect.New(typ)
	used, err := binary.Decode(data, binary.BigEndian, value.Interface())
	if err != nil {
		return value.Elem(), err
	}
	if used != len(data) {
		return value.Elem(), fmt.Errorf("got %d bytes but only used %d", len(data), used)
	}
	return value.Elem(), nil
}
