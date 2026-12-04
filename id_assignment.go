package ruleix

import "reflect"

// Equal strings can own different backing storage; equal floating values can
// differ in sign bits. Keep their existing replacement behavior. Fixed value
// IDs and pointer identities can safely retain the existing stored value.
func canReuseIDValue[T comparable]() bool { return reusableIDType(reflect.TypeFor[T]()) }

func reusableIDType(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Pointer, reflect.UnsafePointer, reflect.Chan:
		return true
	case reflect.Array:
		return reusableIDType(t.Elem())
	case reflect.Struct:
		for n := range t.NumField() {
			if !reusableIDType(t.Field(n).Type) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
