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

func _goml_runtime_core_int_hash(x int) uint64 {
    return uint64(x)
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

func array_get__2_Ptr_int(arr [2]*_goml_ref_int, index int) *_goml_ref_int {
    return arr[index]
}

func array_set__2_Ptr_int(arr [2]*_goml_ref_int, index int, value *_goml_ref_int) [2]*_goml_ref_int {
    arr[index] = value
    return arr
}

func array_set__1_Tuple2_int_int(arr [1]_goml_Tuple2_int_int, index int, value _goml_Tuple2_int_int) [1]_goml_Tuple2_int_int {
    arr[index] = value
    return arr
}

func array_set__1_Tuple2_DerivedKey_int(arr [1]_goml_Tuple2_DerivedKey_int, index int, value _goml_Tuple2_DerivedKey_int) [1]_goml_Tuple2_DerivedKey_int {
    arr[index] = value
    return arr
}

type _goml_vec_int struct {
    items []int
}

func vec_new__int() *_goml_vec_int {
    return &_goml_vec_int{
        items: nil,
    }
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_len__int(vec *_goml_vec_int) int {
    return int(len(vec.items))
}

type _goml_vec_Ptr_int struct {
    items []*_goml_ref_int
}

func vec_get__Ptr_int(vec *_goml_vec_Ptr_int, index int) *_goml_ref_int {
    return vec.items[index]
}

type _goml_vec_Tuple2_int_string struct {
    items []_goml_Tuple2_int_string
}

func vec_get__Tuple2_int_string(vec *_goml_vec_Tuple2_int_string, index int) _goml_Tuple2_int_string {
    return vec.items[index]
}

type _goml_vec_Vec_int struct {
    items []*_goml_vec_int
}

func vec_get__Vec_int(vec *_goml_vec_Vec_int, index int) *_goml_vec_int {
    return vec.items[index]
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

type _goml_ref_string struct {
    value string
}

func ref__string(value string) *_goml_ref_string {
    return &_goml_ref_string{
        value: value,
    }
}

func ref_get__string(reference *_goml_ref_string) string {
    return reference.value
}

func ref_set__string(reference *_goml_ref_string, value string) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_int struct {
    value int
}

func ref__int(value int) *_goml_ref_int {
    return &_goml_ref_int{
        value: value,
    }
}

func ref_get__int(reference *_goml_ref_int) int {
    return reference.value
}

func ref_set__int(reference *_goml_ref_int, value int) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_entry_LoggedKey_int struct {
    active bool
    key _goml_LoggedKey
    value int
}

type _goml_map_LoggedKey_int struct {
    buckets map[uint64][]_goml_entry_LoggedKey_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_lookup__LoggedKey_int(m *_goml_map_LoggedKey_int, key _goml_LoggedKey) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_LoggedKey_hash(key)
    var bucket []_goml_entry_LoggedKey_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_LoggedKey_int = bucket[i]
        if entry.active && _goml_PartialEq_LoggedKey_eq(entry.key, key) {
            return entry.value, true, i, h
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    var zero int
    return zero, false, reuse_index, h
}

func hashmap_get__LoggedKey_int(m *_goml_map_LoggedKey_int, key _goml_LoggedKey) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__LoggedKey_int(m, key)
    if ok {
        return _goml_Option__isize{
            _tag: 1,
            _p0: value,
        }
    }
    return _goml_Option__isize{
        _tag: 0,
    }
}

func hashmap_set__LoggedKey_int(m *_goml_map_LoggedKey_int, key _goml_LoggedKey, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_LoggedKey_hash(key)
    var bucket []_goml_entry_LoggedKey_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_LoggedKey_int = bucket[i]
        if entry.active && _goml_PartialEq_LoggedKey_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_LoggedKey_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_LoggedKey_int{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_string_int struct {
    active bool
    key string
    value int
}

type _goml_map_string_int struct {
    indices map[string]int
    entries []_goml_entry_string_int
    membershipVersion uint64
    len int
}

func hashmap_new__string_int() *_goml_map_string_int {
    return &_goml_map_string_int{
        indices: make(map[string]int),
        entries: nil,
        len: 0,
    }
}

func hashmap_len__string_int(m *_goml_map_string_int) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_set__string_int(m *_goml_map_string_int, key string, value int) struct{} {
    if m == nil {
        return struct{}{}
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if found {
        var entry _goml_entry_string_int = m.entries[index]
        if entry.active {
            m.entries[index].value = value
            return struct{}{}
        }
        m.entries[index] = _goml_entry_string_int{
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
    m.entries = append(m.entries, _goml_entry_string_int{
        active: true,
        key: key,
        value: value,
    })
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_int_int struct {
    active bool
    key int
    value int
}

type _goml_map_int_int struct {
    indices map[int]int
    entries []_goml_entry_int_int
    membershipVersion uint64
    len int
}

func hashmap_new__int_int() *_goml_map_int_int {
    return &_goml_map_int_int{
        indices: make(map[int]int),
        entries: nil,
        len: 0,
    }
}

func hashmap_lookup__int_int(m *_goml_map_int_int, key int) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if !found {
        var zero int
        return zero, false, -1, 0
    }
    var entry _goml_entry_int_int = m.entries[index]
    if entry.active {
        return entry.value, true, index, 0
    }
    var zero int
    return zero, false, index, 0
}

func hashmap_get__int_int(m *_goml_map_int_int, key int) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__int_int(m, key)
    if ok {
        return _goml_Option__isize{
            _tag: 1,
            _p0: value,
        }
    }
    return _goml_Option__isize{
        _tag: 0,
    }
}

func hashmap_set__int_int(m *_goml_map_int_int, key int, value int) struct{} {
    if m == nil {
        return struct{}{}
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if found {
        var entry _goml_entry_int_int = m.entries[index]
        if entry.active {
            m.entries[index].value = value
            return struct{}{}
        }
        m.entries[index] = _goml_entry_int_int{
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
    m.entries = append(m.entries, _goml_entry_int_int{
        active: true,
        key: key,
        value: value,
    })
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_DerivedKey_int struct {
    active bool
    key _goml_DerivedKey
    value int
}

type _goml_map_DerivedKey_int struct {
    buckets map[uint64][]_goml_entry_DerivedKey_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__DerivedKey_int() *_goml_map_DerivedKey_int {
    return &_goml_map_DerivedKey_int{
        buckets: make(map[uint64][]_goml_entry_DerivedKey_int),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__DerivedKey_int(m *_goml_map_DerivedKey_int, key _goml_DerivedKey) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_DerivedKey_hash(key)
    var bucket []_goml_entry_DerivedKey_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_DerivedKey_int = bucket[i]
        if entry.active && _goml_PartialEq_DerivedKey_eq(entry.key, key) {
            return entry.value, true, i, h
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    var zero int
    return zero, false, reuse_index, h
}

func hashmap_get__DerivedKey_int(m *_goml_map_DerivedKey_int, key _goml_DerivedKey) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__DerivedKey_int(m, key)
    if ok {
        return _goml_Option__isize{
            _tag: 1,
            _p0: value,
        }
    }
    return _goml_Option__isize{
        _tag: 0,
    }
}

func hashmap_set__DerivedKey_int(m *_goml_map_DerivedKey_int, key _goml_DerivedKey, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_DerivedKey_hash(key)
    var bucket []_goml_entry_DerivedKey_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_DerivedKey_int = bucket[i]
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
        bucket[reuse_index] = _goml_entry_DerivedKey_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_DerivedKey_int{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_string_Vec_int struct {
    active bool
    key string
    value *_goml_vec_int
}

type _goml_map_string_Vec_int struct {
    indices map[string]int
    entries []_goml_entry_string_Vec_int
    membershipVersion uint64
    len int
}

func hashmap_lookup__string_Vec_int(m *_goml_map_string_Vec_int, key string) (*_goml_vec_int, bool, int, uint64) {
    if m == nil {
        var zero *_goml_vec_int
        return zero, false, -1, 0
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if !found {
        var zero *_goml_vec_int
        return zero, false, -1, 0
    }
    var entry _goml_entry_string_Vec_int = m.entries[index]
    if entry.active {
        return entry.value, true, index, 0
    }
    var zero *_goml_vec_int
    return zero, false, index, 0
}

func hashmap_get__string_Vec_int(m *_goml_map_string_Vec_int, key string) _goml_Option__Vec_of_isize {
    var value *_goml_vec_int
    var ok bool
    value, ok, _, _ = hashmap_lookup__string_Vec_int(m, key)
    if ok {
        return _goml_Option__Vec_of_isize{
            _value: value,
        }
    }
    return _goml_Option__Vec_of_isize{}
}

func hashmap_set__string_Vec_int(m *_goml_map_string_Vec_int, key string, value *_goml_vec_int) struct{} {
    if m == nil {
        return struct{}{}
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if found {
        var entry _goml_entry_string_Vec_int = m.entries[index]
        if entry.active {
            m.entries[index].value = value
            return struct{}{}
        }
        m.entries[index] = _goml_entry_string_Vec_int{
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
    m.entries = append(m.entries, _goml_entry_string_Vec_int{
        active: true,
        key: key,
        value: value,
    })
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_Tuple2_LoggedKey_int struct {
    _0 _goml_LoggedKey
    _1 int
}

type _goml_Tuple2_string_int struct {
    _0 string
    _1 int
}

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
}

type _goml_Tuple2_DerivedKey_int struct {
    _0 _goml_DerivedKey
    _1 int
}

type _goml_Tuple2_int_string struct {
    _0 int
    _1 string
}

type _goml_Tuple2_string_Vec_int struct {
    _0 string
    _1 *_goml_vec_int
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

type _goml_LoggedKey struct {
    id int
    log *_goml_ref_string
}

type _goml_DerivedKey struct {
    id int
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Option__Vec_of_isize struct {
    _value *_goml_vec_int
}

func _goml_Hash_DerivedKey_hash(self _goml_DerivedKey) uint64 {
    var t0_source int = 0
    var t0 uint64 = uint64(int(t0_source))
    var h uint64 = t0 + 14695981039346656037
    var t1_source int = 0
    var t1 uint64 = uint64(int(t1_source))
    var t2 uint64 = t1 + 1099511628211
    var t3 uint64 = h * t2
    var t4 int = self.id
    var t5 uint64
    var t6 uint64 = _goml_runtime_core_int_hash(t4)
    t5 = t6
    var h_1 uint64 = t3 + t5
    return h_1
}

func _goml_PartialEq_DerivedKey_eq(self _goml_DerivedKey, other _goml_DerivedKey) bool {
    var t0 int = self.id
    var t1 int = other.id
    var t2 bool = t0 == t1
    return t2
}

func _goml_PartialEq_LoggedKey_eq(self _goml_LoggedKey, other _goml_LoggedKey) bool {
    var t0 *_goml_ref_string = self.log
    var t1 *_goml_ref_string = self.log
    var t2 string
    var t8 string = ref_get__string(t1)
    t2 = t8
    var t3 string = t2 + "E"
    ref_set__string(t0, t3)
    var t4 int = self.id
    var t5 int = other.id
    var t6 bool = t4 == t5
    return t6
}

func _goml_Hash_LoggedKey_hash(self _goml_LoggedKey) uint64 {
    var t0 *_goml_ref_string = self.log
    var t1 *_goml_ref_string = self.log
    var t2 string
    var t7 string = ref_get__string(t1)
    t2 = t7
    var t3 string = t2 + "H"
    ref_set__string(t0, t3)
    var t4 int = self.id
    var t5 uint64 = uint64(int(t4))
    return t5
}

func logged_key(log *_goml_ref_string, label string, id int) _goml_LoggedKey {
    var t0 string
    var t4 string = ref_get__string(log)
    t0 = t4
    var t1 string = t0 + label
    ref_set__string(log, t1)
    var t2 _goml_LoggedKey = _goml_LoggedKey{
        id: id,
        log: log,
    }
    return t2
}

func logged_value(log *_goml_ref_string, label string, value int) int {
    var t0 string
    var t3 string = ref_get__string(log)
    t0 = t3
    var t1 string = t0 + label
    ref_set__string(log, t1)
    return value
}

func main0() struct{} {
    var make_vec func([3]int) *_goml_vec_int = func(values [3]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [3]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }
    var t0 [3]int = [3]int{1, 2, 3}
    var values *_goml_vec_int = make_vec(t0)
    var t1 int = _goml_Vec_isize_len(values)
    var t2 string = _goml_ToString_isize_to_string(t1)
    var t3 string = "" + t2
    var t4 string = t3 + ":"
    var t5 int = vec_get__int(values, 0)
    var t6 string = _goml_ToString_isize_to_string(t5)
    var t7 string = t4 + t6
    var t8 string = t7 + ":"
    var t9 int = vec_get__int(values, 2)
    var t10 string = _goml_ToString_isize_to_string(t9)
    var t11 string = t8 + t10
    println__T_string(t11)
    var empty *_goml_vec_int = _goml_Vec_isize_new()
    var t12 int = _goml_Vec_isize_len(empty)
    println__T_isize(t12)
    var inferred_empty *_goml_vec_int = _goml_Vec_isize_new()
    var t13 int = _goml_Vec_isize_len(inferred_empty)
    println__T_isize(t13)
    var t14 *_goml_ref_int = _goml_Ref_isize_new(1)
    var t15 *_goml_ref_int = _goml_Ref_isize_new(2)
    var source [2]*_goml_ref_int = [2]*_goml_ref_int{t14, t15}
    var copied *_goml_vec_Ptr_int = func(values [2]*_goml_ref_int) *_goml_vec_Ptr_int {
        var storage struct {
            vector _goml_vec_Ptr_int
            values [2]*_goml_ref_int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(source)
    var t16 *_goml_ref_int = array_get__2_Ptr_int(source, 0)
    _goml_Ref_isize_set(t16, 5)
    var index int = 0
    _ = source[index]
    var value *_goml_ref_int = _goml_Ref_isize_new(9)
    var place_parent [2]*_goml_ref_int = source
    var t17 [2]*_goml_ref_int = array_set__2_Ptr_int(place_parent, index, value)
    source = t17
    var t19 *_goml_ref_int = vec_get__Ptr_int(copied, 0)
    var t20 int = _goml_Ref_isize_get(t19)
    var t21 string = _goml_ToString_isize_to_string(t20)
    var t22 string = "" + t21
    var t23 string = t22 + ":"
    var t24 *_goml_ref_int = array_get__2_Ptr_int(source, 0)
    var t25 int = _goml_Ref_isize_get(t24)
    var t26 string = _goml_ToString_isize_to_string(t25)
    var t27 string = t23 + t26
    println__T_string(t27)
    var log *_goml_ref_string = _goml_Ref_string_new("")
    var t28 _goml_LoggedKey = logged_key(log, "A", 1)
    var t29 int = logged_value(log, "a", 10)
    var t30 _goml_Tuple2_LoggedKey_int = _goml_Tuple2_LoggedKey_int{
        _0: t28,
        _1: t29,
    }
    var t31 _goml_LoggedKey = logged_key(log, "B", 1)
    var t32 int = logged_value(log, "b", 20)
    var t33 _goml_Tuple2_LoggedKey_int = _goml_Tuple2_LoggedKey_int{
        _0: t31,
        _1: t32,
    }
    var table *_goml_map_LoggedKey_int = &_goml_map_LoggedKey_int{
        buckets: make(map[uint64][]_goml_entry_LoggedKey_int, 2),
        hashes: make([]uint64, 0, 2),
        len: 0,
    }
    hashmap_set__LoggedKey_int(table, t30._0, t30._1)
    hashmap_set__LoggedKey_int(table, t33._0, t33._1)
    var t35 string = _goml_Ref_string_get(log)
    println__T_string(t35)
    var t36 _goml_LoggedKey = _goml_LoggedKey{
        id: 1,
        log: log,
    }
    var t37 _goml_Option__isize = _goml_HashMap_LoggedKey_isize_get(table, t36)
    var t38 int
    switch t37._tag {
    case 0:
        t38 = 0
    case 1:
        var t132 int = t37._p0
        t38 = t132
    default:
        panic("non-exhaustive match")
    }
    println__T_isize(t38)
    var make_map func([2]_goml_Tuple2_string_int) *_goml_map_string_int = func(values [2]_goml_Tuple2_string_int) *_goml_map_string_int {
        var result *_goml_map_string_int = hashmap_new__string_int()
        for _, entry := range values {
            hashmap_set__string_int(result, entry._0, entry._1)
        }
        return result
    }
    var t39 _goml_Tuple2_string_int = _goml_Tuple2_string_int{
        _0: "a",
        _1: 1,
    }
    var t40 _goml_Tuple2_string_int = _goml_Tuple2_string_int{
        _0: "b",
        _1: 2,
    }
    var t41 [2]_goml_Tuple2_string_int = [2]_goml_Tuple2_string_int{t39, t40}
    var words *_goml_map_string_int = make_map(t41)
    var t42 int = _goml_HashMap_string_isize_len(words)
    println__T_isize(t42)
    var no_words *_goml_map_string_int = _goml_HashMap_string_isize_new()
    var t43 int = _goml_HashMap_string_isize_len(no_words)
    println__T_isize(t43)
    var inferred_no_words *_goml_map_string_int = _goml_HashMap_string_isize_new()
    var t44 int = _goml_HashMap_string_isize_len(inferred_no_words)
    println__T_isize(t44)
    var t45 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 1,
        _1: 10,
    }
    var native_entries [1]_goml_Tuple2_int_int = [1]_goml_Tuple2_int_int{t45}
    var native_first *_goml_map_int_int = &_goml_map_int_int{
        indices: make(map[int]int, 1),
        entries: make([]_goml_entry_int_int, 0, 1),
        len: 0,
    }
    hashmap_set__int_int(native_first, t45._0, t45._1)
    var index_1 int = 0
    _ = native_entries[index_1]
    var value_1 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 2,
        _1: 20,
    }
    var place_parent_1 [1]_goml_Tuple2_int_int = native_entries
    var t46 [1]_goml_Tuple2_int_int = array_set__1_Tuple2_int_int(place_parent_1, index_1, value_1)
    native_entries = t46
    var native_second *_goml_map_int_int = func(values [1]_goml_Tuple2_int_int) *_goml_map_int_int {
        var result *_goml_map_int_int = hashmap_new__int_int()
        for _, entry := range values {
            hashmap_set__int_int(result, entry._0, entry._1)
        }
        return result
    }(native_entries)
    var t48 _goml_Option__isize = _goml_HashMap_isize_isize_get(native_first, 1)
    var t49 int = _goml_Option_isize_unwrap_or(t48, 0)
    var t50 string = _goml_ToString_isize_to_string(t49)
    var t51 string = "" + t50
    var t52 string = t51 + ":"
    var t53 _goml_Option__isize = _goml_HashMap_isize_isize_get(native_second, 1)
    var t54 int = _goml_Option_isize_unwrap_or(t53, 0)
    var t55 string
    var t131 string = __goml_builtin_int_to_string(t54)
    t55 = t131
    var t56 string = t52 + t55
    var t57 string = t56 + ":"
    var t58 _goml_Option__isize
    var key_1 int = 2
    var t130 _goml_Option__isize = hashmap_get__int_int(native_second, key_1)
    t58 = t130
    var t59 int = _goml_Option_isize_unwrap_or(t58, 0)
    var t60 string
    var t129 string = __goml_builtin_int_to_string(t59)
    t60 = t129
    var t61 string = t57 + t60
    var t127 string = _goml_ToString_string_to_string(t61)
    _goml_runtime_core_string_println(t127)
    var t62 _goml_DerivedKey = _goml_DerivedKey{
        id: 1,
    }
    var t63 _goml_Tuple2_DerivedKey_int = _goml_Tuple2_DerivedKey_int{
        _0: t62,
        _1: 30,
    }
    var derived_entries [1]_goml_Tuple2_DerivedKey_int = [1]_goml_Tuple2_DerivedKey_int{t63}
    var derived_first *_goml_map_DerivedKey_int = &_goml_map_DerivedKey_int{
        buckets: make(map[uint64][]_goml_entry_DerivedKey_int, 1),
        hashes: make([]uint64, 0, 1),
        len: 0,
    }
    hashmap_set__DerivedKey_int(derived_first, t63._0, t63._1)
    var index_2 int = 0
    _ = derived_entries[index_2]
    var t64 _goml_DerivedKey = _goml_DerivedKey{
        id: 2,
    }
    var value_2 _goml_Tuple2_DerivedKey_int = _goml_Tuple2_DerivedKey_int{
        _0: t64,
        _1: 40,
    }
    var place_parent_2 [1]_goml_Tuple2_DerivedKey_int = derived_entries
    var t65 [1]_goml_Tuple2_DerivedKey_int = array_set__1_Tuple2_DerivedKey_int(place_parent_2, index_2, value_2)
    derived_entries = t65
    var derived_second *_goml_map_DerivedKey_int = func(values [1]_goml_Tuple2_DerivedKey_int) *_goml_map_DerivedKey_int {
        var result *_goml_map_DerivedKey_int = hashmap_new__DerivedKey_int()
        for _, entry := range values {
            hashmap_set__DerivedKey_int(result, entry._0, entry._1)
        }
        return result
    }(derived_entries)
    var t67 _goml_DerivedKey = _goml_DerivedKey{
        id: 1,
    }
    var t68 _goml_Option__isize
    var t126 _goml_Option__isize = hashmap_get__DerivedKey_int(derived_first, t67)
    t68 = t126
    var t69 int
    var fallback_2 int = 0
    switch t68._tag {
    case 0:
        t69 = fallback_2
    case 1:
        var t125 int = t68._p0
        t69 = t125
    default:
        panic("non-exhaustive match")
    }
    var t70 string
    var t124 string = __goml_builtin_int_to_string(t69)
    t70 = t124
    var t71 string = "" + t70
    var t72 string = t71 + ":"
    var t73 _goml_DerivedKey = _goml_DerivedKey{
        id: 1,
    }
    var t74 _goml_Option__isize
    var t123 _goml_Option__isize = hashmap_get__DerivedKey_int(derived_second, t73)
    t74 = t123
    var t75 int
    var fallback_1 int = 0
    switch t74._tag {
    case 0:
        t75 = fallback_1
    case 1:
        var t122 int = t74._p0
        t75 = t122
    default:
        panic("non-exhaustive match")
    }
    var t76 string
    var t121 string = __goml_builtin_int_to_string(t75)
    t76 = t121
    var t77 string = t72 + t76
    var t78 string = t77 + ":"
    var t79 _goml_DerivedKey = _goml_DerivedKey{
        id: 2,
    }
    var t80 _goml_Option__isize
    var t120 _goml_Option__isize = hashmap_get__DerivedKey_int(derived_second, t79)
    t80 = t120
    var t81 int
    var fallback int = 0
    switch t80._tag {
    case 0:
        t81 = fallback
    case 1:
        var t119 int = t80._p0
        t81 = t119
    default:
        panic("non-exhaustive match")
    }
    var t82 string
    var t118 string = __goml_builtin_int_to_string(t81)
    t82 = t118
    var t83 string = t78 + t82
    var t116 string = _goml_ToString_string_to_string(t83)
    _goml_runtime_core_string_println(t116)
    var t84 _goml_Tuple2_int_string = _goml_Tuple2_int_string{
        _0: 1,
        _1: "a",
    }
    var t85 _goml_Tuple2_int_string = _goml_Tuple2_int_string{
        _0: 2,
        _1: "b",
    }
    var t86 [2]_goml_Tuple2_int_string = [2]_goml_Tuple2_int_string{t84, t85}
    var pairs *_goml_vec_Tuple2_int_string = func(values [2]_goml_Tuple2_int_string) *_goml_vec_Tuple2_int_string {
        var storage struct {
            vector _goml_vec_Tuple2_int_string
            values [2]_goml_Tuple2_int_string
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t86)
    var t87 [2]int = [2]int{1, 2}
    var t88 *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t87)
    var t89 [2]int = [2]int{3, 4}
    var t90 *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t89)
    var t91 [2]*_goml_vec_int = [2]*_goml_vec_int{t88, t90}
    var nested *_goml_vec_Vec_int = func(values [2]*_goml_vec_int) *_goml_vec_Vec_int {
        var storage struct {
            vector _goml_vec_Vec_int
            values [2]*_goml_vec_int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t91)
    var t92 [2]int = [2]int{5, 6}
    var t93 *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t92)
    var t94 _goml_Tuple2_string_Vec_int = _goml_Tuple2_string_Vec_int{
        _0: "values",
        _1: t93,
    }
    var nested_map *_goml_map_string_Vec_int = &_goml_map_string_Vec_int{
        indices: make(map[string]int, 1),
        entries: make([]_goml_entry_string_Vec_int, 0, 1),
        len: 0,
    }
    hashmap_set__string_Vec_int(nested_map, t94._0, t94._1)
    var t96 _goml_Option__Vec_of_isize
    var key string = "values"
    var t115 _goml_Option__Vec_of_isize = hashmap_get__string_Vec_int(nested_map, key)
    t96 = t115
    var t97 int
    switch t96._value != nil {
    case false:
        t97 = 0
    case true:
        var t113 *_goml_vec_int = t96._value
        var t114 int = vec_get__int(t113, 0)
        t97 = t114
    default:
        panic("non-exhaustive match")
    }
    var t98 _goml_Tuple2_int_string = vec_get__Tuple2_int_string(pairs, 1)
    var t99 string = t98._1
    var t100 string = "" + t99
    var t101 string = t100 + ":"
    var t102 *_goml_vec_int = vec_get__Vec_int(nested, 1)
    var t103 int = vec_get__int(t102, 0)
    var t104 string
    var t112 string = __goml_builtin_int_to_string(t103)
    t104 = t112
    var t105 string = t101 + t104
    var t106 string = t105 + ":"
    var t107 string
    var t111 string = __goml_builtin_int_to_string(t97)
    t107 = t111
    var t108 string = t106 + t107
    var t109 string = _goml_ToString_string_to_string(t108)
    _goml_runtime_core_string_println(t109)
    return struct{}{}
}

func _goml_Ref_string_get(self *_goml_ref_string) string {
    var t0 string = ref_get__string(self)
    return t0
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_isize_len(self *_goml_vec_int) int {
    var t0 int = vec_len__int(self)
    return t0
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_Vec_isize_new() *_goml_vec_int {
    var t0 *_goml_vec_int = vec_new__int()
    return t0
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    var t0 *_goml_ref_int = ref__int(value)
    return t0
}

func _goml_Ref_isize_set(self *_goml_ref_int, value int) struct{} {
    ref_set__int(self, value)
    return struct{}{}
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    var t0 int = ref_get__int(self)
    return t0
}

func _goml_Ref_string_new(value string) *_goml_ref_string {
    var t0 *_goml_ref_string = ref__string(value)
    return t0
}

func _goml_HashMap_LoggedKey_isize_get(self *_goml_map_LoggedKey_int, key _goml_LoggedKey) _goml_Option__isize {
    var t0 _goml_Option__isize = hashmap_get__LoggedKey_int(self, key)
    return t0
}

func _goml_HashMap_string_isize_len(self *_goml_map_string_int) int {
    var t0 int = hashmap_len__string_int(self)
    return t0
}

func _goml_HashMap_string_isize_new() *_goml_map_string_int {
    var t0 *_goml_map_string_int = hashmap_new__string_int()
    return t0
}

func _goml_HashMap_isize_isize_get(self *_goml_map_int_int, key int) _goml_Option__isize {
    var t0 _goml_Option__isize = hashmap_get__int_int(self, key)
    return t0
}

func _goml_Option_isize_unwrap_or(self _goml_Option__isize, fallback int) int {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 int = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_string_to_string(self string) string {
    return self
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
