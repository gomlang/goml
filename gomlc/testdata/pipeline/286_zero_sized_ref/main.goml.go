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

type _goml_vec_Ptr_unit struct {
    items []*_goml_ref_unit
}

func vec_new__Ptr_unit() *_goml_vec_Ptr_unit {
    return &_goml_vec_Ptr_unit{
        items: nil,
    }
}

func vec_push__Ptr_unit(vec *_goml_vec_Ptr_unit, elem *_goml_ref_unit) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Ptr_unit(vec *_goml_vec_Ptr_unit, index int) *_goml_ref_unit {
    return vec.items[index]
}

type _goml_vec_Ptr_Empty struct {
    items []*_goml_ref_Empty
}

func vec_new__Ptr_Empty() *_goml_vec_Ptr_Empty {
    return &_goml_vec_Ptr_Empty{
        items: nil,
    }
}

func vec_push__Ptr_Empty(vec *_goml_vec_Ptr_Empty, elem *_goml_ref_Empty) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Ptr_Empty(vec *_goml_vec_Ptr_Empty, index int) *_goml_ref_Empty {
    return vec.items[index]
}

type _goml_vec_Ptr_Nested struct {
    items []*_goml_ref_Nested
}

func vec_new__Ptr_Nested() *_goml_vec_Ptr_Nested {
    return &_goml_vec_Ptr_Nested{
        items: nil,
    }
}

func vec_push__Ptr_Nested(vec *_goml_vec_Ptr_Nested, elem *_goml_ref_Nested) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Ptr_Nested(vec *_goml_vec_Ptr_Nested, index int) *_goml_ref_Nested {
    return vec.items[index]
}

type _goml_vec_Ptr_Array0_unit struct {
    items []*_goml_ref_Array0_unit
}

func vec_new__Ptr_Array0_unit() *_goml_vec_Ptr_Array0_unit {
    return &_goml_vec_Ptr_Array0_unit{
        items: nil,
    }
}

func vec_push__Ptr_Array0_unit(vec *_goml_vec_Ptr_Array0_unit, elem *_goml_ref_Array0_unit) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Ptr_Array0_unit(vec *_goml_vec_Ptr_Array0_unit, index int) *_goml_ref_Array0_unit {
    return vec.items[index]
}

type _goml_vec_Ptr_Array3_unit struct {
    items []*_goml_ref_Array3_unit
}

func vec_new__Ptr_Array3_unit() *_goml_vec_Ptr_Array3_unit {
    return &_goml_vec_Ptr_Array3_unit{
        items: nil,
    }
}

func vec_push__Ptr_Array3_unit(vec *_goml_vec_Ptr_Array3_unit, elem *_goml_ref_Array3_unit) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Ptr_Array3_unit(vec *_goml_vec_Ptr_Array3_unit, index int) *_goml_ref_Array3_unit {
    return vec.items[index]
}

type _goml_vec_Ptr_bool struct {
    items []*_goml_ref_bool
}

func vec_new__Ptr_bool() *_goml_vec_Ptr_bool {
    return &_goml_vec_Ptr_bool{
        items: nil,
    }
}

func vec_push__Ptr_bool(vec *_goml_vec_Ptr_bool, elem *_goml_ref_bool) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Ptr_bool(vec *_goml_vec_Ptr_bool, index int) *_goml_ref_bool {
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

type _goml_ref_unit struct {
    value struct{}
    identity uint8
}

func ref__unit(value struct{}) *_goml_ref_unit {
    return &_goml_ref_unit{
        value: value,
    }
}

func ref_set__unit(reference *_goml_ref_unit, value struct{}) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__unit(a *_goml_ref_unit, b *_goml_ref_unit) bool {
    return a == b
}

func ptr_hash__unit(reference *_goml_ref_unit) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_ref_Empty struct {
    value _goml_Empty
    identity uint8
}

func ref__Empty(value _goml_Empty) *_goml_ref_Empty {
    return &_goml_ref_Empty{
        value: value,
    }
}

func ref_set__Empty(reference *_goml_ref_Empty, value _goml_Empty) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__Empty(a *_goml_ref_Empty, b *_goml_ref_Empty) bool {
    return a == b
}

func ptr_hash__Empty(reference *_goml_ref_Empty) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_ref_Nested struct {
    value _goml_Nested
    identity uint8
}

func ref__Nested(value _goml_Nested) *_goml_ref_Nested {
    return &_goml_ref_Nested{
        value: value,
    }
}

func ref_set__Nested(reference *_goml_ref_Nested, value _goml_Nested) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__Nested(a *_goml_ref_Nested, b *_goml_ref_Nested) bool {
    return a == b
}

func ptr_hash__Nested(reference *_goml_ref_Nested) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_ref_Array0_unit struct {
    value [0]struct{}
    identity uint8
}

func ref__Array0_unit(value [0]struct{}) *_goml_ref_Array0_unit {
    return &_goml_ref_Array0_unit{
        value: value,
    }
}

func ref_set__Array0_unit(reference *_goml_ref_Array0_unit, value [0]struct{}) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__Array0_unit(a *_goml_ref_Array0_unit, b *_goml_ref_Array0_unit) bool {
    return a == b
}

func ptr_hash__Array0_unit(reference *_goml_ref_Array0_unit) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_ref_Array3_unit struct {
    value [3]struct{}
    identity uint8
}

func ref__Array3_unit(value [3]struct{}) *_goml_ref_Array3_unit {
    return &_goml_ref_Array3_unit{
        value: value,
    }
}

func ref_set__Array3_unit(reference *_goml_ref_Array3_unit, value [3]struct{}) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__Array3_unit(a *_goml_ref_Array3_unit, b *_goml_ref_Array3_unit) bool {
    return a == b
}

func ptr_hash__Array3_unit(reference *_goml_ref_Array3_unit) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_ref_bool struct {
    value bool
}

func ref__bool(value bool) *_goml_ref_bool {
    return &_goml_ref_bool{
        value: value,
    }
}

func ref_set__bool(reference *_goml_ref_bool, value bool) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__bool(a *_goml_ref_bool, b *_goml_ref_bool) bool {
    return a == b
}

func ptr_hash__bool(reference *_goml_ref_bool) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_entry_8Ptr_unit_int struct {
    active bool
    key *_goml_ref_unit
    value int
}

type _goml_map_8Ptr_unit_int struct {
    buckets map[uint64][]_goml_entry_8Ptr_unit_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__8Ptr_unit_int() *_goml_map_8Ptr_unit_int {
    return &_goml_map_8Ptr_unit_int{
        buckets: make(map[uint64][]_goml_entry_8Ptr_unit_int),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__8Ptr_unit_int(m *_goml_map_8Ptr_unit_int) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__8Ptr_unit_int(m *_goml_map_8Ptr_unit_int, key *_goml_ref_unit) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_unit_hash(key)
    var bucket []_goml_entry_8Ptr_unit_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_8Ptr_unit_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_unit_eq(entry.key, key) {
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

func hashmap_get__8Ptr_unit_int(m *_goml_map_8Ptr_unit_int, key *_goml_ref_unit) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__8Ptr_unit_int(m, key)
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

func hashmap_set__8Ptr_unit_int(m *_goml_map_8Ptr_unit_int, key *_goml_ref_unit, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_unit_hash(key)
    var bucket []_goml_entry_8Ptr_unit_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_8Ptr_unit_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_unit_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_8Ptr_unit_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_8Ptr_unit_int{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_9Ptr_Empty_int struct {
    active bool
    key *_goml_ref_Empty
    value int
}

type _goml_map_9Ptr_Empty_int struct {
    buckets map[uint64][]_goml_entry_9Ptr_Empty_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__9Ptr_Empty_int() *_goml_map_9Ptr_Empty_int {
    return &_goml_map_9Ptr_Empty_int{
        buckets: make(map[uint64][]_goml_entry_9Ptr_Empty_int),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__9Ptr_Empty_int(m *_goml_map_9Ptr_Empty_int) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__9Ptr_Empty_int(m *_goml_map_9Ptr_Empty_int, key *_goml_ref_Empty) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_Empty_hash(key)
    var bucket []_goml_entry_9Ptr_Empty_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_9Ptr_Empty_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Empty_eq(entry.key, key) {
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

func hashmap_get__9Ptr_Empty_int(m *_goml_map_9Ptr_Empty_int, key *_goml_ref_Empty) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__9Ptr_Empty_int(m, key)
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

func hashmap_set__9Ptr_Empty_int(m *_goml_map_9Ptr_Empty_int, key *_goml_ref_Empty, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_Empty_hash(key)
    var bucket []_goml_entry_9Ptr_Empty_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_9Ptr_Empty_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Empty_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_9Ptr_Empty_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_9Ptr_Empty_int{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_10Ptr_Nested_int struct {
    active bool
    key *_goml_ref_Nested
    value int
}

type _goml_map_10Ptr_Nested_int struct {
    buckets map[uint64][]_goml_entry_10Ptr_Nested_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__10Ptr_Nested_int() *_goml_map_10Ptr_Nested_int {
    return &_goml_map_10Ptr_Nested_int{
        buckets: make(map[uint64][]_goml_entry_10Ptr_Nested_int),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__10Ptr_Nested_int(m *_goml_map_10Ptr_Nested_int) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__10Ptr_Nested_int(m *_goml_map_10Ptr_Nested_int, key *_goml_ref_Nested) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_Nested_hash(key)
    var bucket []_goml_entry_10Ptr_Nested_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_10Ptr_Nested_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Nested_eq(entry.key, key) {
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

func hashmap_get__10Ptr_Nested_int(m *_goml_map_10Ptr_Nested_int, key *_goml_ref_Nested) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__10Ptr_Nested_int(m, key)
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

func hashmap_set__10Ptr_Nested_int(m *_goml_map_10Ptr_Nested_int, key *_goml_ref_Nested, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_Nested_hash(key)
    var bucket []_goml_entry_10Ptr_Nested_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_10Ptr_Nested_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Nested_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_10Ptr_Nested_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_10Ptr_Nested_int{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_15Ptr_Array0_unit_int struct {
    active bool
    key *_goml_ref_Array0_unit
    value int
}

type _goml_map_15Ptr_Array0_unit_int struct {
    buckets map[uint64][]_goml_entry_15Ptr_Array0_unit_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__15Ptr_Array0_unit_int() *_goml_map_15Ptr_Array0_unit_int {
    return &_goml_map_15Ptr_Array0_unit_int{
        buckets: make(map[uint64][]_goml_entry_15Ptr_Array0_unit_int),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__15Ptr_Array0_unit_int(m *_goml_map_15Ptr_Array0_unit_int) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__15Ptr_Array0_unit_int(m *_goml_map_15Ptr_Array0_unit_int, key *_goml_ref_Array0_unit) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_unit_0_hash(key)
    var bucket []_goml_entry_15Ptr_Array0_unit_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_15Ptr_Array0_unit_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_unit_0_eq(entry.key, key) {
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

func hashmap_get__15Ptr_Array0_unit_int(m *_goml_map_15Ptr_Array0_unit_int, key *_goml_ref_Array0_unit) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__15Ptr_Array0_unit_int(m, key)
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

func hashmap_set__15Ptr_Array0_unit_int(m *_goml_map_15Ptr_Array0_unit_int, key *_goml_ref_Array0_unit, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_unit_0_hash(key)
    var bucket []_goml_entry_15Ptr_Array0_unit_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_15Ptr_Array0_unit_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_unit_0_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_15Ptr_Array0_unit_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_15Ptr_Array0_unit_int{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_15Ptr_Array3_unit_int struct {
    active bool
    key *_goml_ref_Array3_unit
    value int
}

type _goml_map_15Ptr_Array3_unit_int struct {
    buckets map[uint64][]_goml_entry_15Ptr_Array3_unit_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__15Ptr_Array3_unit_int() *_goml_map_15Ptr_Array3_unit_int {
    return &_goml_map_15Ptr_Array3_unit_int{
        buckets: make(map[uint64][]_goml_entry_15Ptr_Array3_unit_int),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__15Ptr_Array3_unit_int(m *_goml_map_15Ptr_Array3_unit_int) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__15Ptr_Array3_unit_int(m *_goml_map_15Ptr_Array3_unit_int, key *_goml_ref_Array3_unit) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_unit_3_hash(key)
    var bucket []_goml_entry_15Ptr_Array3_unit_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_15Ptr_Array3_unit_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_unit_3_eq(entry.key, key) {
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

func hashmap_get__15Ptr_Array3_unit_int(m *_goml_map_15Ptr_Array3_unit_int, key *_goml_ref_Array3_unit) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__15Ptr_Array3_unit_int(m, key)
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

func hashmap_set__15Ptr_Array3_unit_int(m *_goml_map_15Ptr_Array3_unit_int, key *_goml_ref_Array3_unit, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_unit_3_hash(key)
    var bucket []_goml_entry_15Ptr_Array3_unit_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_15Ptr_Array3_unit_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_unit_3_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_15Ptr_Array3_unit_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_15Ptr_Array3_unit_int{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_8Ptr_bool_int struct {
    active bool
    key *_goml_ref_bool
    value int
}

type _goml_map_8Ptr_bool_int struct {
    buckets map[uint64][]_goml_entry_8Ptr_bool_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__8Ptr_bool_int() *_goml_map_8Ptr_bool_int {
    return &_goml_map_8Ptr_bool_int{
        buckets: make(map[uint64][]_goml_entry_8Ptr_bool_int),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__8Ptr_bool_int(m *_goml_map_8Ptr_bool_int) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__8Ptr_bool_int(m *_goml_map_8Ptr_bool_int, key *_goml_ref_bool) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_bool_hash(key)
    var bucket []_goml_entry_8Ptr_bool_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_8Ptr_bool_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_bool_eq(entry.key, key) {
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

func hashmap_get__8Ptr_bool_int(m *_goml_map_8Ptr_bool_int, key *_goml_ref_bool) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__8Ptr_bool_int(m, key)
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

func hashmap_set__8Ptr_bool_int(m *_goml_map_8Ptr_bool_int, key *_goml_ref_bool, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_bool_hash(key)
    var bucket []_goml_entry_8Ptr_bool_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_8Ptr_bool_int = bucket[i]
        if entry.active && _goml_PartialEq_Ref_bool_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_8Ptr_bool_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_8Ptr_bool_int{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_Tuple2_unit_Empty struct {
    _0 struct{}
    _1 _goml_Empty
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

type _goml_Empty struct {}

type _goml_Nested struct {
    value _goml_Tuple2_unit_Empty
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func main0() struct{} {
    distinct_T_unit(struct{}{})
    var t0 _goml_Empty = _goml_Empty{}
    distinct__T_Empty(t0)
    var t1 _goml_Empty = _goml_Empty{}
    var t2 _goml_Tuple2_unit_Empty = _goml_Tuple2_unit_Empty{
        _0: struct{}{},
        _1: t1,
    }
    var t3 _goml_Nested = _goml_Nested{
        value: t2,
    }
    distinct__T_Nested(t3)
    var empty [0]struct{} = [0]struct{}{}
    distinct_T_unit_0(empty)
    var t4 [3]struct{} = [3]struct{}{struct{}{}, struct{}{}, struct{}{}}
    distinct_T_unit_3(t4)
    distinct__T_bool(false)
    return struct{}{}
}

func distinct_T_unit(value struct{}) struct{} {
    var refs *_goml_vec_Ptr_unit
    var t34 *_goml_vec_Ptr_unit = vec_new__Ptr_unit()
    refs = t34
    var keys *_goml_map_8Ptr_unit_int
    var t33 *_goml_map_8Ptr_unit_int = hashmap_new__8Ptr_unit_int()
    keys = t33
    var for_index int = 0
    var for_limit int = 128
    Loop_loop0:
    for {
        var t28 bool = for_index < for_limit
        if t28 {
            var for_item int = for_index
            var t29 int = for_index + 1
            for_index = t29
            var reference *_goml_ref_unit
            var t32 *_goml_ref_unit = ref__unit(value)
            reference = t32
            vec_push__Ptr_unit(refs, reference)
            hashmap_set__8Ptr_unit_int(keys, reference, for_item)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t27 int = hashmap_len__8Ptr_unit_int(keys)
    t0 = t27
    var t25 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t25)
    var t1 *_goml_ref_unit = vec_get__Ptr_unit(refs, 0)
    var t2 *_goml_ref_unit = vec_get__Ptr_unit(refs, 1)
    var t3 bool = ptr_eq__unit(t1, t2)
    var t23 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t23)
    var t4 *_goml_ref_unit = vec_get__Ptr_unit(refs, 0)
    var t5 *_goml_ref_unit = vec_get__Ptr_unit(refs, 0)
    var t6 bool = ptr_eq__unit(t4, t5)
    var t21 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t21)
    var t7 *_goml_ref_unit = vec_get__Ptr_unit(refs, 127)
    var t8 _goml_Option__isize = hashmap_get__8Ptr_unit_int(keys, t7)
    var t9 int
    var fallback_1 int = -1
    switch t8._tag {
    case 0:
        t9 = fallback_1
    case 1:
        var t20 int = t8._p0
        t9 = t20
    default:
        panic("non-exhaustive match")
    }
    var t18 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t18)
    var t10 *_goml_ref_unit = vec_get__Ptr_unit(refs, 0)
    ref_set__unit(t10, value)
    var t11 *_goml_ref_unit = vec_get__Ptr_unit(refs, 0)
    var t12 _goml_Option__isize = hashmap_get__8Ptr_unit_int(keys, t11)
    var t13 int
    var fallback int = -1
    switch t12._tag {
    case 0:
        t13 = fallback
    case 1:
        var t16 int = t12._p0
        t13 = t16
    default:
        panic("non-exhaustive match")
    }
    var t14 string = _goml_ToString_isize_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
}

func distinct__T_Empty(value _goml_Empty) struct{} {
    var refs *_goml_vec_Ptr_Empty
    var t34 *_goml_vec_Ptr_Empty = vec_new__Ptr_Empty()
    refs = t34
    var keys *_goml_map_9Ptr_Empty_int
    var t33 *_goml_map_9Ptr_Empty_int = hashmap_new__9Ptr_Empty_int()
    keys = t33
    var for_index int = 0
    var for_limit int = 128
    Loop_loop0:
    for {
        var t28 bool = for_index < for_limit
        if t28 {
            var for_item int = for_index
            var t29 int = for_index + 1
            for_index = t29
            var reference *_goml_ref_Empty
            var t32 *_goml_ref_Empty = ref__Empty(value)
            reference = t32
            vec_push__Ptr_Empty(refs, reference)
            hashmap_set__9Ptr_Empty_int(keys, reference, for_item)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t27 int = hashmap_len__9Ptr_Empty_int(keys)
    t0 = t27
    var t25 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t25)
    var t1 *_goml_ref_Empty = vec_get__Ptr_Empty(refs, 0)
    var t2 *_goml_ref_Empty = vec_get__Ptr_Empty(refs, 1)
    var t3 bool = ptr_eq__Empty(t1, t2)
    var t23 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t23)
    var t4 *_goml_ref_Empty = vec_get__Ptr_Empty(refs, 0)
    var t5 *_goml_ref_Empty = vec_get__Ptr_Empty(refs, 0)
    var t6 bool = ptr_eq__Empty(t4, t5)
    var t21 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t21)
    var t7 *_goml_ref_Empty = vec_get__Ptr_Empty(refs, 127)
    var t8 _goml_Option__isize = hashmap_get__9Ptr_Empty_int(keys, t7)
    var t9 int
    var fallback_1 int = -1
    switch t8._tag {
    case 0:
        t9 = fallback_1
    case 1:
        var t20 int = t8._p0
        t9 = t20
    default:
        panic("non-exhaustive match")
    }
    var t18 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t18)
    var t10 *_goml_ref_Empty = vec_get__Ptr_Empty(refs, 0)
    ref_set__Empty(t10, value)
    var t11 *_goml_ref_Empty = vec_get__Ptr_Empty(refs, 0)
    var t12 _goml_Option__isize = hashmap_get__9Ptr_Empty_int(keys, t11)
    var t13 int
    var fallback int = -1
    switch t12._tag {
    case 0:
        t13 = fallback
    case 1:
        var t16 int = t12._p0
        t13 = t16
    default:
        panic("non-exhaustive match")
    }
    var t14 string = _goml_ToString_isize_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
}

func distinct__T_Nested(value _goml_Nested) struct{} {
    var refs *_goml_vec_Ptr_Nested
    var t34 *_goml_vec_Ptr_Nested = vec_new__Ptr_Nested()
    refs = t34
    var keys *_goml_map_10Ptr_Nested_int
    var t33 *_goml_map_10Ptr_Nested_int = hashmap_new__10Ptr_Nested_int()
    keys = t33
    var for_index int = 0
    var for_limit int = 128
    Loop_loop0:
    for {
        var t28 bool = for_index < for_limit
        if t28 {
            var for_item int = for_index
            var t29 int = for_index + 1
            for_index = t29
            var reference *_goml_ref_Nested
            var t32 *_goml_ref_Nested = ref__Nested(value)
            reference = t32
            vec_push__Ptr_Nested(refs, reference)
            hashmap_set__10Ptr_Nested_int(keys, reference, for_item)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t27 int = hashmap_len__10Ptr_Nested_int(keys)
    t0 = t27
    var t25 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t25)
    var t1 *_goml_ref_Nested = vec_get__Ptr_Nested(refs, 0)
    var t2 *_goml_ref_Nested = vec_get__Ptr_Nested(refs, 1)
    var t3 bool = ptr_eq__Nested(t1, t2)
    var t23 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t23)
    var t4 *_goml_ref_Nested = vec_get__Ptr_Nested(refs, 0)
    var t5 *_goml_ref_Nested = vec_get__Ptr_Nested(refs, 0)
    var t6 bool = ptr_eq__Nested(t4, t5)
    var t21 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t21)
    var t7 *_goml_ref_Nested = vec_get__Ptr_Nested(refs, 127)
    var t8 _goml_Option__isize = hashmap_get__10Ptr_Nested_int(keys, t7)
    var t9 int
    var fallback_1 int = -1
    switch t8._tag {
    case 0:
        t9 = fallback_1
    case 1:
        var t20 int = t8._p0
        t9 = t20
    default:
        panic("non-exhaustive match")
    }
    var t18 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t18)
    var t10 *_goml_ref_Nested = vec_get__Ptr_Nested(refs, 0)
    ref_set__Nested(t10, value)
    var t11 *_goml_ref_Nested = vec_get__Ptr_Nested(refs, 0)
    var t12 _goml_Option__isize = hashmap_get__10Ptr_Nested_int(keys, t11)
    var t13 int
    var fallback int = -1
    switch t12._tag {
    case 0:
        t13 = fallback
    case 1:
        var t16 int = t12._p0
        t13 = t16
    default:
        panic("non-exhaustive match")
    }
    var t14 string = _goml_ToString_isize_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
}

func distinct_T_unit_0(value [0]struct{}) struct{} {
    var refs *_goml_vec_Ptr_Array0_unit
    var t34 *_goml_vec_Ptr_Array0_unit = vec_new__Ptr_Array0_unit()
    refs = t34
    var keys *_goml_map_15Ptr_Array0_unit_int
    var t33 *_goml_map_15Ptr_Array0_unit_int = hashmap_new__15Ptr_Array0_unit_int()
    keys = t33
    var for_index int = 0
    var for_limit int = 128
    Loop_loop0:
    for {
        var t28 bool = for_index < for_limit
        if t28 {
            var for_item int = for_index
            var t29 int = for_index + 1
            for_index = t29
            var reference *_goml_ref_Array0_unit
            var t32 *_goml_ref_Array0_unit = ref__Array0_unit(value)
            reference = t32
            vec_push__Ptr_Array0_unit(refs, reference)
            hashmap_set__15Ptr_Array0_unit_int(keys, reference, for_item)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t27 int = hashmap_len__15Ptr_Array0_unit_int(keys)
    t0 = t27
    var t25 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t25)
    var t1 *_goml_ref_Array0_unit = vec_get__Ptr_Array0_unit(refs, 0)
    var t2 *_goml_ref_Array0_unit = vec_get__Ptr_Array0_unit(refs, 1)
    var t3 bool = ptr_eq__Array0_unit(t1, t2)
    var t23 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t23)
    var t4 *_goml_ref_Array0_unit = vec_get__Ptr_Array0_unit(refs, 0)
    var t5 *_goml_ref_Array0_unit = vec_get__Ptr_Array0_unit(refs, 0)
    var t6 bool = ptr_eq__Array0_unit(t4, t5)
    var t21 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t21)
    var t7 *_goml_ref_Array0_unit = vec_get__Ptr_Array0_unit(refs, 127)
    var t8 _goml_Option__isize = hashmap_get__15Ptr_Array0_unit_int(keys, t7)
    var t9 int
    var fallback_1 int = -1
    switch t8._tag {
    case 0:
        t9 = fallback_1
    case 1:
        var t20 int = t8._p0
        t9 = t20
    default:
        panic("non-exhaustive match")
    }
    var t18 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t18)
    var t10 *_goml_ref_Array0_unit = vec_get__Ptr_Array0_unit(refs, 0)
    ref_set__Array0_unit(t10, value)
    var t11 *_goml_ref_Array0_unit = vec_get__Ptr_Array0_unit(refs, 0)
    var t12 _goml_Option__isize = hashmap_get__15Ptr_Array0_unit_int(keys, t11)
    var t13 int
    var fallback int = -1
    switch t12._tag {
    case 0:
        t13 = fallback
    case 1:
        var t16 int = t12._p0
        t13 = t16
    default:
        panic("non-exhaustive match")
    }
    var t14 string = _goml_ToString_isize_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
}

func distinct_T_unit_3(value [3]struct{}) struct{} {
    var refs *_goml_vec_Ptr_Array3_unit
    var t34 *_goml_vec_Ptr_Array3_unit = vec_new__Ptr_Array3_unit()
    refs = t34
    var keys *_goml_map_15Ptr_Array3_unit_int
    var t33 *_goml_map_15Ptr_Array3_unit_int = hashmap_new__15Ptr_Array3_unit_int()
    keys = t33
    var for_index int = 0
    var for_limit int = 128
    Loop_loop0:
    for {
        var t28 bool = for_index < for_limit
        if t28 {
            var for_item int = for_index
            var t29 int = for_index + 1
            for_index = t29
            var reference *_goml_ref_Array3_unit
            var t32 *_goml_ref_Array3_unit = ref__Array3_unit(value)
            reference = t32
            vec_push__Ptr_Array3_unit(refs, reference)
            hashmap_set__15Ptr_Array3_unit_int(keys, reference, for_item)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t27 int = hashmap_len__15Ptr_Array3_unit_int(keys)
    t0 = t27
    var t25 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t25)
    var t1 *_goml_ref_Array3_unit = vec_get__Ptr_Array3_unit(refs, 0)
    var t2 *_goml_ref_Array3_unit = vec_get__Ptr_Array3_unit(refs, 1)
    var t3 bool = ptr_eq__Array3_unit(t1, t2)
    var t23 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t23)
    var t4 *_goml_ref_Array3_unit = vec_get__Ptr_Array3_unit(refs, 0)
    var t5 *_goml_ref_Array3_unit = vec_get__Ptr_Array3_unit(refs, 0)
    var t6 bool = ptr_eq__Array3_unit(t4, t5)
    var t21 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t21)
    var t7 *_goml_ref_Array3_unit = vec_get__Ptr_Array3_unit(refs, 127)
    var t8 _goml_Option__isize = hashmap_get__15Ptr_Array3_unit_int(keys, t7)
    var t9 int
    var fallback_1 int = -1
    switch t8._tag {
    case 0:
        t9 = fallback_1
    case 1:
        var t20 int = t8._p0
        t9 = t20
    default:
        panic("non-exhaustive match")
    }
    var t18 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t18)
    var t10 *_goml_ref_Array3_unit = vec_get__Ptr_Array3_unit(refs, 0)
    ref_set__Array3_unit(t10, value)
    var t11 *_goml_ref_Array3_unit = vec_get__Ptr_Array3_unit(refs, 0)
    var t12 _goml_Option__isize = hashmap_get__15Ptr_Array3_unit_int(keys, t11)
    var t13 int
    var fallback int = -1
    switch t12._tag {
    case 0:
        t13 = fallback
    case 1:
        var t16 int = t12._p0
        t13 = t16
    default:
        panic("non-exhaustive match")
    }
    var t14 string = _goml_ToString_isize_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
}

func distinct__T_bool(value bool) struct{} {
    var refs *_goml_vec_Ptr_bool
    var t34 *_goml_vec_Ptr_bool = vec_new__Ptr_bool()
    refs = t34
    var keys *_goml_map_8Ptr_bool_int
    var t33 *_goml_map_8Ptr_bool_int = hashmap_new__8Ptr_bool_int()
    keys = t33
    var for_index int = 0
    var for_limit int = 128
    Loop_loop0:
    for {
        var t28 bool = for_index < for_limit
        if t28 {
            var for_item int = for_index
            var t29 int = for_index + 1
            for_index = t29
            var reference *_goml_ref_bool
            var t32 *_goml_ref_bool = ref__bool(value)
            reference = t32
            vec_push__Ptr_bool(refs, reference)
            hashmap_set__8Ptr_bool_int(keys, reference, for_item)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t27 int = hashmap_len__8Ptr_bool_int(keys)
    t0 = t27
    var t25 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t25)
    var t1 *_goml_ref_bool = vec_get__Ptr_bool(refs, 0)
    var t2 *_goml_ref_bool = vec_get__Ptr_bool(refs, 1)
    var t3 bool = ptr_eq__bool(t1, t2)
    var t23 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t23)
    var t4 *_goml_ref_bool = vec_get__Ptr_bool(refs, 0)
    var t5 *_goml_ref_bool = vec_get__Ptr_bool(refs, 0)
    var t6 bool = ptr_eq__bool(t4, t5)
    var t21 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t21)
    var t7 *_goml_ref_bool = vec_get__Ptr_bool(refs, 127)
    var t8 _goml_Option__isize = hashmap_get__8Ptr_bool_int(keys, t7)
    var t9 int
    var fallback_1 int = -1
    switch t8._tag {
    case 0:
        t9 = fallback_1
    case 1:
        var t20 int = t8._p0
        t9 = t20
    default:
        panic("non-exhaustive match")
    }
    var t18 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t18)
    var t10 *_goml_ref_bool = vec_get__Ptr_bool(refs, 0)
    ref_set__bool(t10, value)
    var t11 *_goml_ref_bool = vec_get__Ptr_bool(refs, 0)
    var t12 _goml_Option__isize = hashmap_get__8Ptr_bool_int(keys, t11)
    var t13 int
    var fallback int = -1
    switch t12._tag {
    case 0:
        t13 = fallback
    case 1:
        var t16 int = t12._p0
        t13 = t16
    default:
        panic("non-exhaustive match")
    }
    var t14 string = _goml_ToString_isize_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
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

func _goml_PartialEq_Ref_unit_eq(self *_goml_ref_unit, other *_goml_ref_unit) bool {
    var t0 bool = ptr_eq__unit(self, other)
    return t0
}

func _goml_Hash_Ref_unit_hash(self *_goml_ref_unit) uint64 {
    var t0 uint64 = ptr_hash__unit(self)
    return t0
}

func _goml_PartialEq_Ref_Empty_eq(self *_goml_ref_Empty, other *_goml_ref_Empty) bool {
    var t0 bool = ptr_eq__Empty(self, other)
    return t0
}

func _goml_Hash_Ref_Empty_hash(self *_goml_ref_Empty) uint64 {
    var t0 uint64 = ptr_hash__Empty(self)
    return t0
}

func _goml_PartialEq_Ref_Nested_eq(self *_goml_ref_Nested, other *_goml_ref_Nested) bool {
    var t0 bool = ptr_eq__Nested(self, other)
    return t0
}

func _goml_Hash_Ref_Nested_hash(self *_goml_ref_Nested) uint64 {
    var t0 uint64 = ptr_hash__Nested(self)
    return t0
}

func _goml_PartialEq_Ref_unit_0_eq(self *_goml_ref_Array0_unit, other *_goml_ref_Array0_unit) bool {
    var t0 bool = ptr_eq__Array0_unit(self, other)
    return t0
}

func _goml_Hash_Ref_unit_0_hash(self *_goml_ref_Array0_unit) uint64 {
    var t0 uint64 = ptr_hash__Array0_unit(self)
    return t0
}

func _goml_PartialEq_Ref_unit_3_eq(self *_goml_ref_Array3_unit, other *_goml_ref_Array3_unit) bool {
    var t0 bool = ptr_eq__Array3_unit(self, other)
    return t0
}

func _goml_Hash_Ref_unit_3_hash(self *_goml_ref_Array3_unit) uint64 {
    var t0 uint64 = ptr_hash__Array3_unit(self)
    return t0
}

func _goml_PartialEq_Ref_bool_eq(self *_goml_ref_bool, other *_goml_ref_bool) bool {
    var t0 bool = ptr_eq__bool(self, other)
    return t0
}

func _goml_Hash_Ref_bool_hash(self *_goml_ref_bool) uint64 {
    var t0 uint64 = ptr_hash__bool(self)
    return t0
}

func main() {
    main0()
}
