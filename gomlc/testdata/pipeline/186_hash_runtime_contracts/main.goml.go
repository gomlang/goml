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

type _goml_ref_int32 struct {
    value int32
}

func ref__int32(value int32) *_goml_ref_int32 {
    return &_goml_ref_int32{
        value: value,
    }
}

func ref_get__int32(reference *_goml_ref_int32) int32 {
    return reference.value
}

func ref_set__int32(reference *_goml_ref_int32, value int32) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_CollisionKey struct {
    value _goml_CollisionKey
}

func ref__CollisionKey(value _goml_CollisionKey) *_goml_ref_CollisionKey {
    return &_goml_ref_CollisionKey{
        value: value,
    }
}

func ref_set__CollisionKey(reference *_goml_ref_CollisionKey, value _goml_CollisionKey) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__CollisionKey(a *_goml_ref_CollisionKey, b *_goml_ref_CollisionKey) bool {
    return a == b
}

func ptr_hash__CollisionKey(reference *_goml_ref_CollisionKey) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_entry_CollisionKey_int32 struct {
    active bool
    key _goml_CollisionKey
    value int32
}

type _goml_map_CollisionKey_int32 struct {
    buckets map[uint64][]_goml_entry_CollisionKey_int32
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__CollisionKey_int32() *_goml_map_CollisionKey_int32 {
    return &_goml_map_CollisionKey_int32{
        buckets: make(map[uint64][]_goml_entry_CollisionKey_int32),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__CollisionKey_int32(m *_goml_map_CollisionKey_int32) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__CollisionKey_int32(m *_goml_map_CollisionKey_int32, key _goml_CollisionKey) (int32, bool, int, uint64) {
    if m == nil {
        var zero int32
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_CollisionKey_hash(key)
    var bucket []_goml_entry_CollisionKey_int32 = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_CollisionKey_int32 = bucket[i]
        if entry.active && _goml_PartialEq_CollisionKey_eq(entry.key, key) {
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

func hashmap_get__CollisionKey_int32(m *_goml_map_CollisionKey_int32, key _goml_CollisionKey) _goml_Option__i32 {
    var value int32
    var ok bool
    value, ok, _, _ = hashmap_lookup__CollisionKey_int32(m, key)
    if ok {
        return _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
    }
    return _goml_Option__i32(0)
}

func hashmap_set__CollisionKey_int32(m *_goml_map_CollisionKey_int32, key _goml_CollisionKey, value int32) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_CollisionKey_hash(key)
    var bucket []_goml_entry_CollisionKey_int32 = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_CollisionKey_int32 = bucket[i]
        if entry.active && _goml_PartialEq_CollisionKey_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_CollisionKey_int32{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_CollisionKey_int32{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

func hashmap_remove__CollisionKey_int32(m *_goml_map_CollisionKey_int32, key _goml_CollisionKey) struct{} {
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_CollisionKey_hash(key)
    var bucket []_goml_entry_CollisionKey_int32 = m.buckets[h]
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_CollisionKey_int32 = bucket[i]
        if entry.active && _goml_PartialEq_CollisionKey_eq(entry.key, key) {
            var zero _goml_entry_CollisionKey_int32
            bucket[i] = zero
            m.len = m.len - 1
            m.membershipVersion = m.membershipVersion + 1
            return struct{}{}
        }
        i = i + 1
    }
    return struct{}{}
}

type _goml_entry_16Ptr_CollisionKey_string struct {
    active bool
    key *_goml_ref_CollisionKey
    value string
}

type _goml_map_16Ptr_CollisionKey_string struct {
    buckets map[uint64][]_goml_entry_16Ptr_CollisionKey_string
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__16Ptr_CollisionKey_string() *_goml_map_16Ptr_CollisionKey_string {
    return &_goml_map_16Ptr_CollisionKey_string{
        buckets: make(map[uint64][]_goml_entry_16Ptr_CollisionKey_string),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__16Ptr_CollisionKey_string(m *_goml_map_16Ptr_CollisionKey_string, key *_goml_ref_CollisionKey) (string, bool, int, uint64) {
    if m == nil {
        var zero string
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_CollisionKey_hash(key)
    var bucket []_goml_entry_16Ptr_CollisionKey_string = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_16Ptr_CollisionKey_string = bucket[i]
        if entry.active && _goml_PartialEq_Ref_CollisionKey_eq(entry.key, key) {
            return entry.value, true, i, h
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    var zero string
    return zero, false, reuse_index, h
}

func hashmap_get__16Ptr_CollisionKey_string(m *_goml_map_16Ptr_CollisionKey_string, key *_goml_ref_CollisionKey) _goml_Option__string {
    var value string
    var ok bool
    value, ok, _, _ = hashmap_lookup__16Ptr_CollisionKey_string(m, key)
    if ok {
        return _goml_Option__string{
            _tag: 1,
            _p0: value,
        }
    }
    return _goml_Option__string{
        _tag: 0,
    }
}

func hashmap_set__16Ptr_CollisionKey_string(m *_goml_map_16Ptr_CollisionKey_string, key *_goml_ref_CollisionKey, value string) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_CollisionKey_hash(key)
    var bucket []_goml_entry_16Ptr_CollisionKey_string = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_16Ptr_CollisionKey_string = bucket[i]
        if entry.active && _goml_PartialEq_Ref_CollisionKey_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_16Ptr_CollisionKey_string{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_16Ptr_CollisionKey_string{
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

type _goml_FloatKey struct {
    value float64
}

type _goml_CollisionKey struct {
    value int32
}

type _goml_Ordering uint8

const (
    _goml_Less _goml_Ordering = 0
    _goml_Equal _goml_Ordering = 1
    _goml_Greater _goml_Ordering = 2
)

type _goml_Option__Ordering struct {
    _p0 _goml_Ordering
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

type _goml_Option__i32 uint64

func _goml_PartialEq_CollisionKey_eq(self _goml_CollisionKey, other _goml_CollisionKey) bool {
    var t0 int32 = self.value
    var t1 int32 = other.value
    var t2 bool = t0 == t1
    return t2
}

func _goml_Hash_CollisionKey_hash(self _goml_CollisionKey) uint64 {
    return 1
}

func print_opt_int(value _goml_Option__i32) struct{} {
    switch value != _goml_Option__i32(0) {
    case false:
        var value_1 string = "none"
        var t0 string = _goml_ToString_string_to_string(value_1)
        _goml_runtime_core_string_println(t0)
        return struct{}{}
    case true:
        var t2 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        var t3 string = _goml_ToString_i32_to_string(t2)
        _goml_runtime_core_string_println(t3)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func float_comparison_contracts() struct{} {
    var zero32 float32 = 0
    var negative_zero32 float32 = -zero32
    var t0 bool = zero32 == negative_zero32
    var t1 string
    var t34 string = _goml_runtime_core_bool_to_string(t0)
    t1 = t34
    var t32 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t32)
    var zero64 float64 = 0
    var negative_zero64 float64 = -zero64
    var t2 bool = zero64 == negative_zero64
    var t3 string
    var t31 string = _goml_runtime_core_bool_to_string(t2)
    t3 = t31
    var t29 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t29)
    var t4 bool
    var t28 bool = _goml_PartialEq_f64_eq(zero64, negative_zero64)
    t4 = t28
    var t5 string
    var t27 string = _goml_runtime_core_bool_to_string(t4)
    t5 = t27
    var t25 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t25)
    var nan float64 = zero64 / zero64
    var t6 bool = nan == nan
    var t7 string
    var t24 string = _goml_runtime_core_bool_to_string(t6)
    t7 = t24
    var t22 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t22)
    var t8 _goml_Option__Ordering
    var t16 bool = nan < nan
    if t16 {
        var t17 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: _goml_Less,
            _tag: 1,
        }
        t8 = t17
    } else {
        var t18 bool = nan > nan
        if t18 {
            var t19 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Greater,
                _tag: 1,
            }
            t8 = t19
        } else {
            var t20 bool = nan == nan
            if t20 {
                var t21 _goml_Option__Ordering = _goml_Option__Ordering{
                    _p0: _goml_Equal,
                    _tag: 1,
                }
                t8 = t21
            } else {
                t8 = _goml_Option__Ordering{
                    _tag: 0,
                }
            }
        }
    }
    var t9 bool
    var t14 bool = _goml_Option_Ordering_is_some(t8)
    var t15 bool = !t14
    t9 = t15
    var t10 string
    var t13 string = _goml_runtime_core_bool_to_string(t9)
    t10 = t13
    var t11 string = _goml_ToString_string_to_string(t10)
    _goml_runtime_core_string_println(t11)
    return struct{}{}
}

func collision_contracts() struct{} {
    var values *_goml_map_CollisionKey_int32 = _goml_HashMap_CollisionKey_i32_new()
    var t0 _goml_CollisionKey = _goml_CollisionKey{
        value: 1,
    }
    _goml_HashMap_CollisionKey_i32_set(values, t0, 10)
    var t1 _goml_CollisionKey = _goml_CollisionKey{
        value: 2,
    }
    _goml_HashMap_CollisionKey_i32_set(values, t1, 20)
    var t2 _goml_CollisionKey = _goml_CollisionKey{
        value: 3,
    }
    _goml_HashMap_CollisionKey_i32_set(values, t2, 30)
    var t3 _goml_CollisionKey = _goml_CollisionKey{
        value: 2,
    }
    _goml_HashMap_CollisionKey_i32_remove(values, t3)
    var t4 _goml_CollisionKey = _goml_CollisionKey{
        value: 1,
    }
    var t5 _goml_Option__i32 = _goml_HashMap_CollisionKey_i32_get(values, t4)
    print_opt_int(t5)
    var t6 _goml_CollisionKey = _goml_CollisionKey{
        value: 2,
    }
    var t7 _goml_Option__i32 = _goml_HashMap_CollisionKey_i32_get(values, t6)
    print_opt_int(t7)
    var t8 _goml_CollisionKey = _goml_CollisionKey{
        value: 3,
    }
    var t9 _goml_Option__i32 = _goml_HashMap_CollisionKey_i32_get(values, t8)
    print_opt_int(t9)
    var t10 _goml_CollisionKey = _goml_CollisionKey{
        value: 4,
    }
    _goml_HashMap_CollisionKey_i32_set(values, t10, 40)
    var t11 int = _goml_HashMap_CollisionKey_i32_len(values)
    println__T_isize(t11)
    var t12 _goml_CollisionKey = _goml_CollisionKey{
        value: 4,
    }
    var t13 _goml_Option__i32
    var t53 _goml_Option__i32 = hashmap_get__CollisionKey_int32(values, t12)
    t13 = t53
    print_opt_int(t13)
    var t14 _goml_CollisionKey = _goml_CollisionKey{
        value: 4,
    }
    var value_1 int32 = 41
    hashmap_set__CollisionKey_int32(values, t14, value_1)
    var t15 int
    var t51 int = hashmap_len__CollisionKey_int32(values)
    t15 = t51
    var t49 string = _goml_ToString_isize_to_string(t15)
    _goml_runtime_core_string_println(t49)
    var t16 _goml_CollisionKey = _goml_CollisionKey{
        value: 4,
    }
    var t17 _goml_Option__i32
    var t48 _goml_Option__i32 = hashmap_get__CollisionKey_int32(values, t16)
    t17 = t48
    switch t17 != _goml_Option__i32(0) {
    case false:
        println__T_string("none")
    case true:
        var t46 int32 = int32(int64(uint64(t17) - 1) - 2147483648)
        println__T_i32(t46)
    default:
        panic("non-exhaustive match")
    }
    var t18 _goml_CollisionKey = _goml_CollisionKey{
        value: 99,
    }
    hashmap_remove__CollisionKey_int32(values, t18)
    var t19 _goml_CollisionKey = _goml_CollisionKey{
        value: 99,
    }
    hashmap_remove__CollisionKey_int32(values, t19)
    var t20 int
    var t42 int = hashmap_len__CollisionKey_int32(values)
    t20 = t42
    var t40 string = _goml_ToString_isize_to_string(t20)
    _goml_runtime_core_string_println(t40)
    var index *_goml_ref_int32
    var value int32 = 0
    var t39 *_goml_ref_int32 = ref__int32(value)
    index = t39
    Loop_loop0:
    for {
        var t25 int32
        var t38 int32 = ref_get__int32(index)
        t25 = t38
        var t26 bool = t25 < 2000
        if t26 {
            var t27 int32
            var t37 int32 = ref_get__int32(index)
            t27 = t37
            var t28 int32 = 1000 + t27
            var key _goml_CollisionKey = _goml_CollisionKey{
                value: t28,
            }
            var t29 int32
            var t36 int32 = ref_get__int32(index)
            t29 = t36
            hashmap_set__CollisionKey_int32(values, key, t29)
            hashmap_remove__CollisionKey_int32(values, key)
            var t30 int32
            var t33 int32 = ref_get__int32(index)
            t30 = t33
            var t31 int32 = t30 + 1
            ref_set__int32(index, t31)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t21 int
    var t24 int = hashmap_len__CollisionKey_int32(values)
    t21 = t24
    var t22 string = _goml_ToString_isize_to_string(t21)
    _goml_runtime_core_string_println(t22)
    return struct{}{}
}

func reference_contracts() struct{} {
    var values *_goml_map_16Ptr_CollisionKey_string = _goml_HashMap_Ref_CollisionKey_string_new()
    var t0 _goml_CollisionKey = _goml_CollisionKey{
        value: 1,
    }
    var key *_goml_ref_CollisionKey = _goml_Ref_CollisionKey_new(t0)
    var t1 _goml_CollisionKey = _goml_CollisionKey{
        value: 1,
    }
    var equal_value *_goml_ref_CollisionKey = _goml_Ref_CollisionKey_new(t1)
    var value string = "identity"
    hashmap_set__16Ptr_CollisionKey_string(values, key, value)
    var t2 bool
    var t33 bool = ptr_eq__CollisionKey(key, key)
    t2 = t33
    var t31 string = _goml_ToString_bool_to_string(t2)
    _goml_runtime_core_string_println(t31)
    var t3 bool
    var t30 bool = ptr_eq__CollisionKey(key, equal_value)
    t3 = t30
    var t28 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t28)
    var t4 uint64
    var t27 uint64 = ptr_hash__CollisionKey(key)
    t4 = t27
    var t5 uint64
    var t26 uint64 = ptr_hash__CollisionKey(key)
    t5 = t26
    var t6 bool = t4 == t5
    var t24 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t24)
    var t7 _goml_Option__string
    var t23 _goml_Option__string = hashmap_get__16Ptr_CollisionKey_string(values, key)
    t7 = t23
    switch t7._tag {
    case 0:
        println__T_string("none")
    case 1:
        var t21 string = t7._p0
        println__T_string(t21)
    default:
        panic("non-exhaustive match")
    }
    var t8 _goml_Option__string
    var t19 _goml_Option__string = hashmap_get__16Ptr_CollisionKey_string(values, equal_value)
    t8 = t19
    switch t8._tag {
    case 0:
        println__T_string("none")
    case 1:
        var t17 string = t8._p0
        println__T_string(t17)
    default:
        panic("non-exhaustive match")
    }
    var t9 _goml_CollisionKey = _goml_CollisionKey{
        value: 99,
    }
    ref_set__CollisionKey(key, t9)
    var t10 _goml_Option__string
    var t14 _goml_Option__string = hashmap_get__16Ptr_CollisionKey_string(values, key)
    t10 = t14
    switch t10._tag {
    case 0:
        println__T_string("none")
        return struct{}{}
    case 1:
        var t12 string = t10._p0
        println__T_string(t12)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    float_comparison_contracts()
    collision_contracts()
    reference_contracts()
    return struct{}{}
}

func _goml_PartialEq_f64_eq(self float64, other float64) bool {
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

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_HashMap_CollisionKey_i32_new() *_goml_map_CollisionKey_int32 {
    var t0 *_goml_map_CollisionKey_int32 = hashmap_new__CollisionKey_int32()
    return t0
}

func _goml_HashMap_CollisionKey_i32_set(self *_goml_map_CollisionKey_int32, key _goml_CollisionKey, value int32) struct{} {
    hashmap_set__CollisionKey_int32(self, key, value)
    return struct{}{}
}

func _goml_HashMap_CollisionKey_i32_remove(self *_goml_map_CollisionKey_int32, key _goml_CollisionKey) struct{} {
    hashmap_remove__CollisionKey_int32(self, key)
    return struct{}{}
}

func _goml_HashMap_CollisionKey_i32_get(self *_goml_map_CollisionKey_int32, key _goml_CollisionKey) _goml_Option__i32 {
    var t0 _goml_Option__i32 = hashmap_get__CollisionKey_int32(self, key)
    return t0
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_HashMap_CollisionKey_i32_len(self *_goml_map_CollisionKey_int32) int {
    var t0 int = hashmap_len__CollisionKey_int32(self)
    return t0
}

func _goml_HashMap_Ref_CollisionKey_string_new() *_goml_map_16Ptr_CollisionKey_string {
    var t0 *_goml_map_16Ptr_CollisionKey_string = hashmap_new__16Ptr_CollisionKey_string()
    return t0
}

func _goml_Ref_CollisionKey_new(value _goml_CollisionKey) *_goml_ref_CollisionKey {
    var t0 *_goml_ref_CollisionKey = ref__CollisionKey(value)
    return t0
}

func _goml_PartialEq_Ref_CollisionKey_eq(self *_goml_ref_CollisionKey, other *_goml_ref_CollisionKey) bool {
    var t0 bool = ptr_eq__CollisionKey(self, other)
    return t0
}

func _goml_Hash_Ref_CollisionKey_hash(self *_goml_ref_CollisionKey) uint64 {
    var t0 uint64 = ptr_hash__CollisionKey(self)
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

func _goml_Option_Ordering_is_some(self _goml_Option__Ordering) bool {
    switch self._tag {
    case 0:
        return false
    case 1:
        return true
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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
