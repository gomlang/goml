package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint8 struct {
    items []uint8
}

func vec_with_capacity__uint8(capacity int) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: make([]uint8, 0, capacity),
    }
}

func vec_push__uint8(vec *_goml_vec_uint8, elem uint8) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__uint8(vec *_goml_vec_uint8, index int) uint8 {
    return vec.items[index]
}

func vec_len__uint8(vec *_goml_vec_uint8) int {
    return int(len(vec.items))
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_entry_string_int32 struct {
    active bool
    key string
    value int32
}

type _goml_map_string_int32 struct {
    indices map[string]int
    entries []_goml_entry_string_int32
    membershipVersion uint64
    len int
}

func hashmap_new__string_int32() *_goml_map_string_int32 {
    return &_goml_map_string_int32{
        indices: make(map[string]int),
        entries: nil,
        len: 0,
    }
}

func hashmap_lookup__string_int32(m *_goml_map_string_int32, key string) (int32, bool, int, uint64) {
    if m == nil {
        var zero int32
        return zero, false, -1, 0
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if !found {
        var zero int32
        return zero, false, -1, 0
    }
    var entry _goml_entry_string_int32 = m.entries[index]
    if entry.active {
        return entry.value, true, index, 0
    }
    var zero int32
    return zero, false, index, 0
}

func hashmap_get__string_int32(m *_goml_map_string_int32, key string) _goml_Option__i32 {
    var value int32
    var ok bool
    value, ok, _, _ = hashmap_lookup__string_int32(m, key)
    if ok {
        return _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
    }
    return _goml_Option__i32(0)
}

func hashmap_set__string_int32(m *_goml_map_string_int32, key string, value int32) struct{} {
    if m == nil {
        return struct{}{}
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if found {
        var entry _goml_entry_string_int32 = m.entries[index]
        if entry.active {
            m.entries[index].value = value
            return struct{}{}
        }
        m.entries[index] = _goml_entry_string_int32{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    index = len(m.entries)
    m.indices[key] = index
    m.entries = append(m.entries, _goml_entry_string_int32{
        active: true,
        key: key,
        value: value,
    })
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_FloatNatural struct {
    words *_goml_vec_uint32
}

type _goml_ParsedFloat struct {
    valid bool
    negative bool
    special int
    numerator _goml_FloatNatural
    decimal_exponent int
    binary_exponent int
    hexadecimal bool
    significant_digits int
}

type _goml_Ordering uint8

type _goml_Option__i32 uint64

func fetch(flag bool) _goml_Option__i32 {
    var m *_goml_map_string_int32 = hashmap_new__string_int32()
    if flag {
        var key_1 string = "a"
        var value int32 = 7
        hashmap_set__string_int32(m, key_1, value)
    }
    var t0 _goml_Option__i32
    var key string = "a"
    t0 = hashmap_get__string_int32(m, key)
    var t1 int32
    if t0 == _goml_Option__i32(0) {
        return _goml_Option__i32(0)
    }
    t1 = int32(int64(uint64(t0) - 1) - 2147483648)
    var t2 int32 = t1 + 1
    return _goml_Option__i32(uint64(int64(t2) + 2147483648) + 1)
}

func main0() struct{} {
    var t0 _goml_Option__i32 = fetch(true)
    var t1 string
    if t0 != _goml_Option__i32(0) {
        var t11 int32 = int32(int64(uint64(t0) - 1) - 2147483648)
        var t12 string = i32_to_string(t11)
        t1 = "some=" + t12
    } else {
        t1 = "none"
    }
    var t9 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t9)
    var t2 _goml_Option__i32 = fetch(false)
    var t3 string
    if t2 != _goml_Option__i32(0) {
        var t6 int32 = int32(int64(uint64(t2) - 1) - 2147483648)
        var t7 string = i32_to_string(t6)
        t3 = "some=" + t7
    } else {
        t3 = "none"
    }
    var t4 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t4)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func signed_decimal_string(value int64) string {
    if value < 0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        return "-" + t3
    } else {
        var t5 uint64 = uint64(int64(value))
        return decimal_string(t5)
    }
}

func decimal_string(value uint64) string {
    if value == 0 {
        return "0"
    }
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    for remaining > 0 {
        var t17 uint64 = remaining % 10
        var t18 uint8 = uint8(uint64(t17))
        var t19 uint8 = t18 + 48
        vec_push__uint8(reversed, t19)
        var compound_old_1 uint64 = remaining
        var compound_value_1 uint64 = 10
        remaining = compound_old_1 / compound_value_1
    }
    var t1 int = vec_len__uint8(reversed)
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int = vec_len__uint8(reversed)
        if offset < t4 {
            var t6 int = vec_len__uint8(reversed)
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            offset = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    return t2._1
}

func main() {
    main0()
}
