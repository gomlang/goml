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

func _goml_runtime_core_int_hash(x int) uint64 {
    return uint64(x)
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_entry_DerivedKey_string struct {
    active bool
    key _goml_DerivedKey
    value string
}

type _goml_map_DerivedKey_string struct {
    buckets map[uint64][]_goml_entry_DerivedKey_string
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__DerivedKey_string() *_goml_map_DerivedKey_string {
    return &_goml_map_DerivedKey_string{
        buckets: make(map[uint64][]_goml_entry_DerivedKey_string),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__DerivedKey_string(m *_goml_map_DerivedKey_string, key _goml_DerivedKey) (string, bool, int, uint64) {
    if m == nil {
        var zero string
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_DerivedKey_hash(key)
    var bucket []_goml_entry_DerivedKey_string = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_DerivedKey_string = bucket[i]
        if entry.active && _goml_PartialEq_DerivedKey_eq(entry.key, key) {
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

func hashmap_get__DerivedKey_string(m *_goml_map_DerivedKey_string, key _goml_DerivedKey) _goml_Option__string {
    var value string
    var ok bool
    value, ok, _, _ = hashmap_lookup__DerivedKey_string(m, key)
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

func hashmap_set__DerivedKey_string(m *_goml_map_DerivedKey_string, key _goml_DerivedKey, value string) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_DerivedKey_hash(key)
    var bucket []_goml_entry_DerivedKey_string = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_DerivedKey_string = bucket[i]
        if entry.active && _goml_PartialEq_DerivedKey_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_DerivedKey_string{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_DerivedKey_string{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_CustomKey_string struct {
    active bool
    key _goml_CustomKey
    value string
}

type _goml_map_CustomKey_string struct {
    buckets map[uint64][]_goml_entry_CustomKey_string
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__CustomKey_string() *_goml_map_CustomKey_string {
    return &_goml_map_CustomKey_string{
        buckets: make(map[uint64][]_goml_entry_CustomKey_string),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__CustomKey_string(m *_goml_map_CustomKey_string, key _goml_CustomKey) (string, bool, int, uint64) {
    if m == nil {
        var zero string
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_CustomKey_hash(key)
    var bucket []_goml_entry_CustomKey_string = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_CustomKey_string = bucket[i]
        if entry.active && _goml_PartialEq_CustomKey_eq(entry.key, key) {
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

func hashmap_get__CustomKey_string(m *_goml_map_CustomKey_string, key _goml_CustomKey) _goml_Option__string {
    var value string
    var ok bool
    value, ok, _, _ = hashmap_lookup__CustomKey_string(m, key)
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

func hashmap_set__CustomKey_string(m *_goml_map_CustomKey_string, key _goml_CustomKey, value string) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_CustomKey_hash(key)
    var bucket []_goml_entry_CustomKey_string = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_CustomKey_string = bucket[i]
        if entry.active && _goml_PartialEq_CustomKey_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_CustomKey_string{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_CustomKey_string{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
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

type _goml_DerivedKey struct {
    value int
}

type _goml_CustomKey struct {
    value int
}

type _goml_Rank struct {
    value int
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

func _goml_PartialEq_DerivedKey_eq(self _goml_DerivedKey, other _goml_DerivedKey) bool {
    var t0 int = self.value
    var t1 int = other.value
    var t2 bool = t0 == t1
    return t2
}

func _goml_Hash_DerivedKey_hash(self _goml_DerivedKey) uint64 {
    var t0_source int = 0
    var t0 uint64 = uint64(int(t0_source))
    var h uint64 = t0 + 14695981039346656037
    var t1_source int = 0
    var t1 uint64 = uint64(int(t1_source))
    var t2 uint64 = t1 + 1099511628211
    var t3 uint64 = h * t2
    var t4 int = self.value
    var t5 uint64
    var t6 uint64 = _goml_runtime_core_int_hash(t4)
    t5 = t6
    var h_1 uint64 = t3 + t5
    return h_1
}

func _goml_PartialEq_CustomKey_eq(self _goml_CustomKey, other _goml_CustomKey) bool {
    var t0 int = self.value
    var t1 int = t0 % 10
    var t2 int = other.value
    var t3 int = t2 % 10
    var t4 bool = t1 == t3
    return t4
}

func _goml_Hash_CustomKey_hash(self _goml_CustomKey) uint64 {
    var t0 int = self.value
    var t1 int = t0 % 10
    var t2 uint64 = uint64(int(t1))
    return t2
}

func main0() struct{} {
    var derived _goml_DerivedKey = _goml_DerivedKey{
        value: 7,
    }
    var custom _goml_CustomKey = _goml_CustomKey{
        value: 9,
    }
    var t0 _goml_DerivedKey = _goml_DerivedKey{
        value: 7,
    }
    var t1 bool = equal__T_DerivedKey(derived, t0)
    println__T_bool(t1)
    var t2 _goml_DerivedKey = _goml_DerivedKey{
        value: 8,
    }
    var t3 bool = _goml_PartialEq_DerivedKey_eq(derived, t2)
    println__T_bool(t3)
    var t4 _goml_CustomKey = _goml_CustomKey{
        value: 19,
    }
    var t5 bool = equal__T_CustomKey(custom, t4)
    println__T_bool(t5)
    var t6 _goml_CustomKey = _goml_CustomKey{
        value: 20,
    }
    var t7 bool = _goml_PartialEq_CustomKey_eq(custom, t6)
    var t8 bool = !t7
    var t9 string = _goml_ToString_bool_to_string(t8)
    println__T_string(t9)
    var derived_map *_goml_map_DerivedKey_string = _goml_HashMap_DerivedKey_string_new()
    _goml_HashMap_DerivedKey_string_set(derived_map, derived, "derived")
    var t10 _goml_DerivedKey = _goml_DerivedKey{
        value: 7,
    }
    var t11 _goml_Option__string
    var t48 _goml_Option__string = hashmap_get__DerivedKey_string(derived_map, t10)
    t11 = t48
    var t12 string = _goml_Option_string_unwrap_or(t11, "missing")
    var t46 string = _goml_ToString_string_to_string(t12)
    _goml_runtime_core_string_println(t46)
    var custom_map *_goml_map_CustomKey_string
    var t45 *_goml_map_CustomKey_string = hashmap_new__CustomKey_string()
    custom_map = t45
    var value string = "custom"
    hashmap_set__CustomKey_string(custom_map, custom, value)
    var t13 _goml_CustomKey = _goml_CustomKey{
        value: 19,
    }
    var t14 _goml_Option__string
    var t43 _goml_Option__string = hashmap_get__CustomKey_string(custom_map, t13)
    t14 = t43
    var t15 string
    var fallback string = "missing"
    switch t14._tag {
    case 0:
        t15 = fallback
    case 1:
        var t42 string = t14._p0
        t15 = t42
    default:
        panic("non-exhaustive match")
    }
    var t40 string = _goml_ToString_string_to_string(t15)
    _goml_runtime_core_string_println(t40)
    var high _goml_Rank = _goml_Rank{
        value: 2,
    }
    var low _goml_Rank = _goml_Rank{
        value: 1,
    }
    var t16 bool
    var t39 bool = std_cmp_trait_default_PartialOrd_lt_Self_Rank(high, low)
    t16 = t39
    var t17 string
    var t38 string = _goml_runtime_core_bool_to_string(t16)
    t17 = t38
    var t36 string = _goml_ToString_string_to_string(t17)
    _goml_runtime_core_string_println(t36)
    var t18 bool
    var t35 bool = std_cmp_trait_default_PartialOrd_le_Self_Rank(high, high)
    t18 = t35
    var t19 string
    var t34 string = _goml_runtime_core_bool_to_string(t18)
    t19 = t34
    var t32 string = _goml_ToString_string_to_string(t19)
    _goml_runtime_core_string_println(t32)
    var t20 bool
    var t31 bool = std_cmp_trait_default_PartialOrd_gt_Self_Rank(low, high)
    t20 = t31
    var t21 string
    var t30 string = _goml_runtime_core_bool_to_string(t20)
    t21 = t30
    var t28 string = _goml_ToString_string_to_string(t21)
    _goml_runtime_core_string_println(t28)
    var t22 bool
    var t27 bool = std_cmp_trait_default_PartialOrd_ge_Self_Rank(low, low)
    t22 = t27
    var t23 string
    var t26 string = _goml_runtime_core_bool_to_string(t22)
    t23 = t26
    var t24 string = _goml_ToString_string_to_string(t23)
    _goml_runtime_core_string_println(t24)
    return struct{}{}
}

func _goml_PartialEq_isize_eq(self int, other int) bool {
    var t0 bool = self == other
    return t0
}

func std_cmp_trait_default_PartialOrd_lt_Self_Rank(self _goml_Rank, other _goml_Rank) bool {
    var t0 _goml_Ordering
    var t1 int = self.value
    var t2 int = other.value
    var t3 bool = t1 > t2
    var t4 _goml_Ordering
    if t3 {
        t4 = _goml_Less
    } else {
        var t5 int = self.value
        var t6 int = other.value
        var t7 bool = t5 < t6
        if t7 {
            t4 = _goml_Greater
        } else {
            t4 = _goml_Equal
        }
    }
    t0 = t4
    switch t0 {
    case _goml_Less:
        return true
    case _goml_Equal:
        return false
    case _goml_Greater:
        return false
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_trait_default_PartialOrd_le_Self_Rank(self _goml_Rank, other _goml_Rank) bool {
    var t0 _goml_Ordering
    var t3 int = self.value
    var t4 int = other.value
    var t5 bool = t3 > t4
    var t6 _goml_Ordering
    if t5 {
        t6 = _goml_Less
    } else {
        var t7 int = self.value
        var t8 int = other.value
        var t9 bool = t7 < t8
        if t9 {
            t6 = _goml_Greater
        } else {
            t6 = _goml_Equal
        }
    }
    t0 = t6
    var t1 bool
    switch t0 {
    case _goml_Less:
        t1 = false
    case _goml_Equal:
        t1 = false
    case _goml_Greater:
        t1 = true
    default:
        panic("non-exhaustive match")
    }
    var t2 bool = !t1
    return t2
}

func std_cmp_trait_default_PartialOrd_gt_Self_Rank(self _goml_Rank, other _goml_Rank) bool {
    var t0 _goml_Ordering
    var t1 int = self.value
    var t2 int = other.value
    var t3 bool = t1 > t2
    var t4 _goml_Ordering
    if t3 {
        t4 = _goml_Less
    } else {
        var t5 int = self.value
        var t6 int = other.value
        var t7 bool = t5 < t6
        if t7 {
            t4 = _goml_Greater
        } else {
            t4 = _goml_Equal
        }
    }
    t0 = t4
    switch t0 {
    case _goml_Less:
        return false
    case _goml_Equal:
        return false
    case _goml_Greater:
        return true
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_trait_default_PartialOrd_ge_Self_Rank(self _goml_Rank, other _goml_Rank) bool {
    var t0 _goml_Ordering
    var t3 int = self.value
    var t4 int = other.value
    var t5 bool = t3 > t4
    var t6 _goml_Ordering
    if t5 {
        t6 = _goml_Less
    } else {
        var t7 int = self.value
        var t8 int = other.value
        var t9 bool = t7 < t8
        if t9 {
            t6 = _goml_Greater
        } else {
            t6 = _goml_Equal
        }
    }
    t0 = t6
    var t1 bool
    switch t0 {
    case _goml_Less:
        t1 = true
    case _goml_Equal:
        t1 = false
    case _goml_Greater:
        t1 = false
    default:
        panic("non-exhaustive match")
    }
    var t2 bool = !t1
    return t2
}

func println__T_bool(value bool) struct{} {
    var t0 string
    var t2 string = _goml_runtime_core_bool_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func equal__T_DerivedKey(left _goml_DerivedKey, right _goml_DerivedKey) bool {
    var t0 int = left.value
    var t1 int = right.value
    var t2 bool = _goml_PartialEq_isize_eq(t0, t1)
    return t2
}

func equal__T_CustomKey(left _goml_CustomKey, right _goml_CustomKey) bool {
    var t0 int = left.value
    var t1 int = t0 % 10
    var t2 int = right.value
    var t3 int = t2 % 10
    var t4 bool = t1 == t3
    return t4
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_HashMap_DerivedKey_string_new() *_goml_map_DerivedKey_string {
    var t0 *_goml_map_DerivedKey_string = hashmap_new__DerivedKey_string()
    return t0
}

func _goml_HashMap_DerivedKey_string_set(self *_goml_map_DerivedKey_string, key _goml_DerivedKey, value string) struct{} {
    hashmap_set__DerivedKey_string(self, key, value)
    return struct{}{}
}

func _goml_Option_string_unwrap_or(self _goml_Option__string, fallback string) string {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 string = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
