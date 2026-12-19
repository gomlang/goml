package main

import (
    _goml_os "os"
    _goml_reflect "reflect"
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

type _goml_ref_Point struct {
    value _goml_Point
}

func ref__Point(value _goml_Point) *_goml_ref_Point {
    return &_goml_ref_Point{
        value: value,
    }
}

func ref_set__Point(reference *_goml_ref_Point, value _goml_Point) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__Point(a *_goml_ref_Point, b *_goml_ref_Point) bool {
    return a == b
}

func ptr_hash__Point(reference *_goml_ref_Point) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_ref_Key struct {
    value _goml_Key
}

func ref__Key(value _goml_Key) *_goml_ref_Key {
    return &_goml_ref_Key{
        value: value,
    }
}

func ptr_eq__Key(a *_goml_ref_Key, b *_goml_ref_Key) bool {
    return a == b
}

func ptr_hash__Key(reference *_goml_ref_Key) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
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

type _goml_entry_9Ptr_Point_int32 struct {
    active bool
    key *_goml_ref_Point
    value int32
}

type _goml_map_9Ptr_Point_int32 struct {
    buckets map[uint64][]_goml_entry_9Ptr_Point_int32
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__9Ptr_Point_int32() *_goml_map_9Ptr_Point_int32 {
    return &_goml_map_9Ptr_Point_int32{
        buckets: make(map[uint64][]_goml_entry_9Ptr_Point_int32),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__9Ptr_Point_int32(m *_goml_map_9Ptr_Point_int32, key *_goml_ref_Point) (int32, bool, int, uint64) {
    if m == nil {
        var zero int32
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_Point_hash(key)
    var bucket []_goml_entry_9Ptr_Point_int32 = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_9Ptr_Point_int32 = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Point_eq(entry.key, key) {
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

func hashmap_get__9Ptr_Point_int32(m *_goml_map_9Ptr_Point_int32, key *_goml_ref_Point) _goml_Option__i32 {
    var value int32
    var ok bool
    value, ok, _, _ = hashmap_lookup__9Ptr_Point_int32(m, key)
    if ok {
        return _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
    }
    return _goml_Option__i32(0)
}

func hashmap_set__9Ptr_Point_int32(m *_goml_map_9Ptr_Point_int32, key *_goml_ref_Point, value int32) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_Point_hash(key)
    var bucket []_goml_entry_9Ptr_Point_int32 = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_9Ptr_Point_int32 = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Point_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_9Ptr_Point_int32{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_9Ptr_Point_int32{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_7Ptr_Key_int32 struct {
    active bool
    key *_goml_ref_Key
    value int32
}

type _goml_map_7Ptr_Key_int32 struct {
    buckets map[uint64][]_goml_entry_7Ptr_Key_int32
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__7Ptr_Key_int32() *_goml_map_7Ptr_Key_int32 {
    return &_goml_map_7Ptr_Key_int32{
        buckets: make(map[uint64][]_goml_entry_7Ptr_Key_int32),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__7Ptr_Key_int32(m *_goml_map_7Ptr_Key_int32, key *_goml_ref_Key) (int32, bool, int, uint64) {
    if m == nil {
        var zero int32
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_Key_hash(key)
    var bucket []_goml_entry_7Ptr_Key_int32 = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_7Ptr_Key_int32 = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Key_eq(entry.key, key) {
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

func hashmap_get__7Ptr_Key_int32(m *_goml_map_7Ptr_Key_int32, key *_goml_ref_Key) _goml_Option__i32 {
    var value int32
    var ok bool
    value, ok, _, _ = hashmap_lookup__7Ptr_Key_int32(m, key)
    if ok {
        return _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
    }
    return _goml_Option__i32(0)
}

func hashmap_set__7Ptr_Key_int32(m *_goml_map_7Ptr_Key_int32, key *_goml_ref_Key, value int32) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_Key_hash(key)
    var bucket []_goml_entry_7Ptr_Key_int32 = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_7Ptr_Key_int32 = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Key_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_7Ptr_Key_int32{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_7Ptr_Key_int32{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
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

type _goml_Point struct {
    x int32
    y int32
}

type _goml_Ordering uint8

type _goml_Key struct {
    _p1 _goml_Point
    _p0 int32
    _tag uint8
}

type _goml_Option__i32 uint64

func _goml_Hash_Key_hash(self _goml_Key) uint64 {
    switch self._tag {
    case 0:
        var t0_source int = 0
        var t0 uint64 = uint64(int(t0_source))
        var t1 uint64 = t0 + 14695981039346656037
        var h uint64 = t1 + 1
        return h
    case 1:
        var t2 int32 = self._p0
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
    case 2:
        var t10 _goml_Point = self._p1
        var t11_source int = 0
        var t11 uint64 = uint64(int(t11_source))
        var t12 uint64 = t11 + 14695981039346656037
        var h_3 uint64 = t12 + 3
        var t13_source int = 0
        var t13 uint64 = uint64(int(t13_source))
        var t14 uint64 = t13 + 1099511628211
        var t15 uint64 = h_3 * t14
        var t16 uint64
        var t17_source int = 0
        var t17 uint64 = uint64(int(t17_source))
        var h_5 uint64 = t17 + 14695981039346656037
        var t18_source int = 0
        var t18 uint64 = uint64(int(t18_source))
        var t19 uint64 = t18 + 1099511628211
        var t20 uint64 = h_5 * t19
        var t21 int32 = t10.x
        var t22 uint64 = _goml_Hash_i32_hash(t21)
        var h_6 uint64 = t20 + t22
        var t23_source int = 0
        var t23 uint64 = uint64(int(t23_source))
        var t24 uint64 = t23 + 1099511628211
        var t25 uint64 = h_6 * t24
        var t26 int32 = t10.y
        var t27 uint64 = _goml_Hash_i32_hash(t26)
        var h_7 uint64 = t25 + t27
        t16 = h_7
        var h_4 uint64 = t15 + t16
        return h_4
    default:
        panic("non-exhaustive match")
    }
}

func _goml_PartialEq_Key_eq(self _goml_Key, other _goml_Key) bool {
    switch other._tag {
    case 0:
        switch self._tag {
        case 0:
            return true
        default:
            return false
        }
    case 1:
        var t0 int32 = other._p0
        switch self._tag {
        case 1:
            var t1 int32 = self._p0
            var t2 bool = t1 == t0
            return t2
        default:
            return false
        }
    case 2:
        var t3 _goml_Point = other._p1
        switch self._tag {
        case 2:
            var t4 _goml_Point = self._p1
            var t5 bool
            var t9 int32 = t4.x
            var t10 int32 = t3.x
            var t11 bool = _goml_PartialEq_i32_eq(t9, t10)
            t5 = t11
            if t5 {
                var t6 int32 = t4.y
                var t7 int32 = t3.y
                var t8 bool = _goml_PartialEq_i32_eq(t6, t7)
                return t8
            } else {
                return false
            }
        default:
            return false
        }
    default:
        panic("non-exhaustive match")
    }
}

func print_opt_int(x _goml_Option__i32) struct{} {
    switch x != _goml_Option__i32(0) {
    case false:
        var value string = "none"
        var t0 string = _goml_ToString_string_to_string(value)
        _goml_runtime_core_string_println(t0)
        return struct{}{}
    case true:
        var t2 int32 = int32(int64(uint64(x) - 1) - 2147483648)
        var t3 string = _goml_ToString_i32_to_string(t2)
        _goml_runtime_core_string_println(t3)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var m1 *_goml_map_Key_int32 = _goml_HashMap_Key_i32_new()
    _goml_HashMap_Key_i32_set(m1, _goml_Key{
        _tag: 0,
    }, 10)
    var t0 _goml_Key = _goml_Key{
        _p0: 1,
        _tag: 1,
    }
    _goml_HashMap_Key_i32_set(m1, t0, 20)
    var t1 int = _goml_HashMap_Key_i32_len(m1)
    println__T_isize(t1)
    var t2 _goml_Option__i32 = _goml_HashMap_Key_i32_get(m1, _goml_Key{
        _tag: 0,
    })
    print_opt_int(t2)
    var t3 _goml_Key = _goml_Key{
        _p0: 1,
        _tag: 1,
    }
    var t4 bool = _goml_HashMap_Key_i32_contains(m1, t3)
    println__T_bool(t4)
    var t5 _goml_Key = _goml_Key{
        _p0: 1,
        _tag: 1,
    }
    _goml_HashMap_Key_i32_remove(m1, t5)
    var t6 _goml_Key = _goml_Key{
        _p0: 1,
        _tag: 1,
    }
    var t7 bool = _goml_HashMap_Key_i32_contains(m1, t6)
    println__T_bool(t7)
    var t8 int = _goml_HashMap_Key_i32_len(m1)
    println__T_isize(t8)
    var m2 *_goml_map_9Ptr_Point_int32 = _goml_HashMap_Ref_Point_i32_new()
    var t9 _goml_Point = _goml_Point{
        x: 1,
        y: 2,
    }
    var p1_ *_goml_ref_Point = _goml_Ref_Point_new(t9)
    var t10 _goml_Point = _goml_Point{
        x: 1,
        y: 2,
    }
    var p2_ *_goml_ref_Point = _goml_Ref_Point_new(t10)
    _goml_HashMap_Ref_Point_i32_set(m2, p1_, 99)
    var t11 _goml_Option__i32 = _goml_HashMap_Ref_Point_i32_get(m2, p1_)
    switch t11 != _goml_Option__i32(0) {
    case false:
        println__T_string("none")
    case true:
        var t38 int32 = int32(int64(uint64(t11) - 1) - 2147483648)
        println__T_i32(t38)
    default:
        panic("non-exhaustive match")
    }
    var t12 _goml_Option__i32
    var t36 _goml_Option__i32 = hashmap_get__9Ptr_Point_int32(m2, p2_)
    t12 = t36
    switch t12 != _goml_Option__i32(0) {
    case false:
        println__T_string("none")
    case true:
        var t34 int32 = int32(int64(uint64(t12) - 1) - 2147483648)
        println__T_i32(t34)
    default:
        panic("non-exhaustive match")
    }
    var t13 _goml_Point = _goml_Point{
        x: 9,
        y: 8,
    }
    ref_set__Point(p1_, t13)
    var t14 _goml_Option__i32
    var t31 _goml_Option__i32 = hashmap_get__9Ptr_Point_int32(m2, p1_)
    t14 = t31
    switch t14 != _goml_Option__i32(0) {
    case false:
        println__T_string("none")
    case true:
        var t29 int32 = int32(int64(uint64(t14) - 1) - 2147483648)
        println__T_i32(t29)
    default:
        panic("non-exhaustive match")
    }
    var t15 bool
    var t27 bool = ptr_eq__Point(p1_, p2_)
    t15 = t27
    var t25 string = _goml_ToString_bool_to_string(t15)
    _goml_runtime_core_string_println(t25)
    var m3 *_goml_map_7Ptr_Key_int32
    var t24 *_goml_map_7Ptr_Key_int32 = hashmap_new__7Ptr_Key_int32()
    m3 = t24
    var t16 _goml_Key = _goml_Key{
        _p0: 7,
        _tag: 1,
    }
    var k1 *_goml_ref_Key
    var t23 *_goml_ref_Key = ref__Key(t16)
    k1 = t23
    var value int32 = 123
    hashmap_set__7Ptr_Key_int32(m3, k1, value)
    var t17 _goml_Option__i32
    var t21 _goml_Option__i32 = hashmap_get__7Ptr_Key_int32(m3, k1)
    t17 = t21
    switch t17 != _goml_Option__i32(0) {
    case false:
        println__T_string("none")
        return struct{}{}
    case true:
        var t19 int32 = int32(int64(uint64(t17) - 1) - 2147483648)
        println__T_i32(t19)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Hash_i32_hash(self int32) uint64 {
    var t0 uint64 = _goml_runtime_core_int32_hash(self)
    return t0
}

func _goml_PartialEq_i32_eq(self int32, other int32) bool {
    var t0 bool = self == other
    return t0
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

func _goml_HashMap_Key_i32_new() *_goml_map_Key_int32 {
    var t0 *_goml_map_Key_int32 = hashmap_new__Key_int32()
    return t0
}

func _goml_HashMap_Key_i32_set(self *_goml_map_Key_int32, key _goml_Key, value int32) struct{} {
    hashmap_set__Key_int32(self, key, value)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_HashMap_Key_i32_len(self *_goml_map_Key_int32) int {
    var t0 int = hashmap_len__Key_int32(self)
    return t0
}

func _goml_HashMap_Key_i32_get(self *_goml_map_Key_int32, key _goml_Key) _goml_Option__i32 {
    var t0 _goml_Option__i32 = hashmap_get__Key_int32(self, key)
    return t0
}

func println__T_bool(value bool) struct{} {
    var t0 string
    var t2 string = _goml_runtime_core_bool_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_HashMap_Key_i32_contains(self *_goml_map_Key_int32, key _goml_Key) bool {
    var t0 bool = hashmap_contains__Key_int32(self, key)
    return t0
}

func _goml_HashMap_Key_i32_remove(self *_goml_map_Key_int32, key _goml_Key) struct{} {
    hashmap_remove__Key_int32(self, key)
    return struct{}{}
}

func _goml_HashMap_Ref_Point_i32_new() *_goml_map_9Ptr_Point_int32 {
    var t0 *_goml_map_9Ptr_Point_int32 = hashmap_new__9Ptr_Point_int32()
    return t0
}

func _goml_Ref_Point_new(value _goml_Point) *_goml_ref_Point {
    var t0 *_goml_ref_Point = ref__Point(value)
    return t0
}

func _goml_HashMap_Ref_Point_i32_set(self *_goml_map_9Ptr_Point_int32, key *_goml_ref_Point, value int32) struct{} {
    hashmap_set__9Ptr_Point_int32(self, key, value)
    return struct{}{}
}

func _goml_HashMap_Ref_Point_i32_get(self *_goml_map_9Ptr_Point_int32, key *_goml_ref_Point) _goml_Option__i32 {
    var t0 _goml_Option__i32 = hashmap_get__9Ptr_Point_int32(self, key)
    return t0
}

func _goml_PartialEq_Ref_Point_eq(self *_goml_ref_Point, other *_goml_ref_Point) bool {
    var t0 bool = ptr_eq__Point(self, other)
    return t0
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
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

func _goml_Hash_Ref_Point_hash(self *_goml_ref_Point) uint64 {
    var t0 uint64 = ptr_hash__Point(self)
    return t0
}

func _goml_PartialEq_Ref_Key_eq(self *_goml_ref_Key, other *_goml_ref_Key) bool {
    var t0 bool = ptr_eq__Key(self, other)
    return t0
}

func _goml_Hash_Ref_Key_hash(self *_goml_ref_Key) uint64 {
    var t0 uint64 = ptr_hash__Key(self)
    return t0
}

func main() {
    main0()
}
