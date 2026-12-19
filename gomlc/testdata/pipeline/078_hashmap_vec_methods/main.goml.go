package main

import (
    _goml_os "os"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_int32_hash(x int32) uint64 {
    return uint64(x)
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_int struct {
    items []int
}

func vec_new__int() *_goml_vec_int {
    return &_goml_vec_int{
        items: nil,
    }
}

func vec_push__int(vec *_goml_vec_int, elem int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_len__int(vec *_goml_vec_int) int {
    return int(len(vec.items))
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

type _goml_entry_Key_int32 struct {
    active bool
    key _goml_Key
    value int32
}

type _goml_map_Key_int32 struct {
    buckets map[uint64][]_goml_entry_Key_int32
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__Key_int32() *_goml_map_Key_int32 {
    return &_goml_map_Key_int32{
        buckets: make(map[uint64][]_goml_entry_Key_int32),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__Key_int32(m *_goml_map_Key_int32) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__Key_int32(m *_goml_map_Key_int32, key _goml_Key) (int32, bool, int, uint64) {
    if m == nil {
        var zero int32
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Key_hash(key)
    var bucket []_goml_entry_Key_int32 = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_Key_int32 = bucket[i]
        if entry.active && _goml_PartialEq_Key_eq(entry.key, key) {
            return entry.value, true, i, h
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    var zero int32
    return zero, false, reuse_index, h
}

func hashmap_get__Key_int32(m *_goml_map_Key_int32, key _goml_Key) _goml_Option__i32 {
    var value int32
    var ok bool
    value, ok, _, _ = hashmap_lookup__Key_int32(m, key)
    if ok {
        return _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
    }
    return _goml_Option__i32(0)
}

func hashmap_set__Key_int32(m *_goml_map_Key_int32, key _goml_Key, value int32) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Key_hash(key)
    var bucket []_goml_entry_Key_int32 = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_Key_int32 = bucket[i]
        if entry.active && _goml_PartialEq_Key_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_Key_int32{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_Key_int32{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

func hashmap_remove__Key_int32(m *_goml_map_Key_int32, key _goml_Key) struct{} {
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Key_hash(key)
    var bucket []_goml_entry_Key_int32 = m.buckets[h]
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_Key_int32 = bucket[i]
        if entry.active && _goml_PartialEq_Key_eq(entry.key, key) {
            var zero _goml_entry_Key_int32
            bucket[i] = zero
            m.len = m.len - 1
            m.membershipVersion = m.membershipVersion + 1
            return struct{}{}
        }
        i = i + 1
    }
    return struct{}{}
}

func hashmap_contains__Key_int32(m *_goml_map_Key_int32, key _goml_Key) bool {
    if m == nil {
        return false
    }
    var h uint64 = _goml_Hash_Key_hash(key)
    var bucket []_goml_entry_Key_int32 = m.buckets[h]
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_Key_int32 = bucket[i]
        if entry.active && _goml_PartialEq_Key_eq(entry.key, key) {
            return true
        }
        i = i + 1
    }
    return false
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

type _goml_Key uint64

type _goml_Option__i32 uint64

func _goml_Hash_Key_hash(self _goml_Key) uint64 {
    switch self != _goml_Key(0) {
    case false:
        var t0_source int = 0
        var t0 uint64 = uint64(int(t0_source))
        var t1 uint64 = t0 + 14695981039346656037
        var h uint64 = t1 + 1
        return h
    case true:
        var t2 int32 = int32(int64(uint64(self) - 1) - 2147483648)
        var t3_source int = 0
        var t3 uint64 = uint64(int(t3_source))
        var t4 uint64 = t3 + 14695981039346656037
        var h_1 uint64 = t4 + 2
        var t5_source int = 0
        var t5 uint64 = uint64(int(t5_source))
        var t6 uint64 = t5 + 1099511628211
        var t7 uint64 = h_1 * t6
        var t8 uint64
        var t9 uint64 = _goml_runtime_core_int32_hash(t2)
        t8 = t9
        var h_2 uint64 = t7 + t8
        return h_2
    default:
        panic("non-exhaustive match")
    }
}

func _goml_PartialEq_Key_eq(self _goml_Key, other _goml_Key) bool {
    switch other != _goml_Key(0) {
    case false:
        switch self != _goml_Key(0) {
        case false:
            return true
        default:
            return false
        }
    case true:
        var t0 int32 = int32(int64(uint64(other) - 1) - 2147483648)
        switch self != _goml_Key(0) {
        case true:
            var t1 int32 = int32(int64(uint64(self) - 1) - 2147483648)
            var t2 bool = t1 == t0
            return t2
        default:
            return false
        }
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var v *_goml_vec_int = _goml_Vec_isize_new()
    _goml_Vec_isize_push(v, 10)
    _goml_Vec_isize_push(v, 20)
    _goml_Vec_isize_push(v, 30)
    var t0 int = _goml_Vec_isize_get(v, 0)
    println__T_isize(t0)
    var t1 int = _goml_Vec_isize_get(v, 1)
    println__T_isize(t1)
    var t2 int
    var index int = 2
    var t38 int = vec_get__int(v, index)
    t2 = t38
    var t36 string = _goml_ToString_isize_to_string(t2)
    _goml_runtime_core_string_println(t36)
    var t3 int
    var t35 int = vec_len__int(v)
    t3 = t35
    var t33 string = _goml_ToString_isize_to_string(t3)
    _goml_runtime_core_string_println(t33)
    var m *_goml_map_Key_int32
    var t32 *_goml_map_Key_int32 = hashmap_new__Key_int32()
    m = t32
    var value_1 int32 = 10
    hashmap_set__Key_int32(m, _goml_Key(0), value_1)
    var t4 _goml_Key = _goml_Key(uint64(int64(1) + 2147483648) + 1)
    var value int32 = 20
    hashmap_set__Key_int32(m, t4, value)
    var t5 int
    var t29 int = hashmap_len__Key_int32(m)
    t5 = t29
    var t27 string = _goml_ToString_isize_to_string(t5)
    _goml_runtime_core_string_println(t27)
    var t6 _goml_Option__i32
    var t26 _goml_Option__i32 = hashmap_get__Key_int32(m, _goml_Key(0))
    t6 = t26
    switch t6 != _goml_Option__i32(0) {
    case false:
        println__T_string("none")
    case true:
        var t24 int32 = int32(int64(uint64(t6) - 1) - 2147483648)
        println__T_i32(t24)
    default:
        panic("non-exhaustive match")
    }
    var t7 _goml_Key = _goml_Key(uint64(int64(1) + 2147483648) + 1)
    var t8 bool
    var t22 bool = hashmap_contains__Key_int32(m, t7)
    t8 = t22
    var t20 string = _goml_ToString_bool_to_string(t8)
    _goml_runtime_core_string_println(t20)
    var t9 _goml_Key = _goml_Key(uint64(int64(1) + 2147483648) + 1)
    hashmap_remove__Key_int32(m, t9)
    var t10 _goml_Key = _goml_Key(uint64(int64(1) + 2147483648) + 1)
    var t11 bool
    var t18 bool = hashmap_contains__Key_int32(m, t10)
    t11 = t18
    var t16 string = _goml_ToString_bool_to_string(t11)
    _goml_runtime_core_string_println(t16)
    var t12 int
    var t15 int = hashmap_len__Key_int32(m)
    t12 = t15
    var t13 string = _goml_ToString_isize_to_string(t12)
    _goml_runtime_core_string_println(t13)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_i32(value int32) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int32_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_isize_new() *_goml_vec_int {
    var t0 *_goml_vec_int = vec_new__int()
    return t0
}

func _goml_Vec_isize_push(self *_goml_vec_int, elem int) struct{} {
    vec_push__int(self, elem)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_isize_get(self *_goml_vec_int, index int) int {
    var t0 int = vec_get__int(self, index)
    return t0
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
    var t1 bool = t0 < 0
    if t1 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        var t5 string = "-" + t4
        return t5
    } else {
        var t6 uint64 = uint64(int64(t0))
        var t7 string = decimal_string(t6)
        return t7
    }
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    var t1 bool = t0 < 0
    if t1 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        var t5 string = "-" + t4
        return t5
    } else {
        var t6 uint64 = uint64(int64(t0))
        var t7 string = decimal_string(t6)
        return t7
    }
}

func signed_decimal_string(value int64) string {
    var t0 bool = value < 0
    if t0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        var t4 string = "-" + t3
        return t4
    } else {
        var t5 uint64 = uint64(int64(value))
        var t6 string = decimal_string(t5)
        return t6
    }
}

func decimal_string(value uint64) string {
    var t0 bool = value == 0
    if t0 {
        return "0"
    } else {}
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    Loop_loop0:
    for {
        var t16 bool = remaining > 0
        if t16 {
            var t17 uint64 = remaining % 10
            var t18 uint8 = uint8(uint64(t17))
            var t19 uint8 = t18 + 48
            vec_push__uint8(reversed, t19)
            var compound_old_1 uint64 = remaining
            var compound_value_1 uint64 = 10
            var t20 uint64 = compound_old_1 / compound_value_1
            remaining = t20
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int
    var t15 int = vec_len__uint8(reversed)
    t1 = t15
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int
        var t14 int = vec_len__uint8(reversed)
        t4 = t14
        var t5 bool = offset < t4
        if t5 {
            var t6 int
            var t13 int = vec_len__uint8(reversed)
            t6 = t13
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            var t10 int = compound_old + compound_value
            offset = t10
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t3 string = t2._1
    return t3
}

func main() {
    main0()
}
