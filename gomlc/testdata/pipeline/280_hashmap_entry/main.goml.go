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

type _goml_entry_Key_int struct {
    active bool
    key _goml_Key
    value int
}

type _goml_map_Key_int struct {
    buckets map[uint64][]_goml_entry_Key_int
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__Key_int() *_goml_map_Key_int {
    return &_goml_map_Key_int{
        buckets: make(map[uint64][]_goml_entry_Key_int),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__Key_int(m *_goml_map_Key_int) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__Key_int(m *_goml_map_Key_int, key _goml_Key) (int, bool, int, uint64) {
    if m == nil {
        var zero int
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Key_hash(key)
    var bucket []_goml_entry_Key_int = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_Key_int = bucket[i]
        if entry.active && _goml_PartialEq_Key_eq(entry.key, key) {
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

func hashmap_get_or_insert_with__Key_int(m *_goml_map_Key_int, key _goml_Key, create func() int) int {
    var previous int
    var found bool
    var index int
    var hash uint64
    previous, found, index, hash = hashmap_lookup__Key_int(m, key)
    _ = previous
    _ = index
    _ = hash
    if found {
        return previous
    }
    if m == nil {
        return create()
    }
    var version uint64 = m.membershipVersion
    var value int = create()
    if version != m.membershipVersion {
        hashmap_set__Key_int(m, key, value)
        return value
    }
    var bucket []_goml_entry_Key_int = m.buckets[hash]
    if index >= 0 {
        bucket[index] = _goml_entry_Key_int{
            active: true,
            key: key,
            value: value,
        }
    } else {
        if len(bucket) == 0 {
            m.hashes = append(m.hashes, hash)
        }
        bucket = append(bucket, _goml_entry_Key_int{
            active: true,
            key: key,
            value: value,
        })
    }
    m.buckets[hash] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return value
}

func hashmap_update__Key_int(m *_goml_map_Key_int, key _goml_Key, update func(int) int) _goml_Option__isize {
    var previous int
    var found bool
    var index int
    var hash uint64
    previous, found, index, hash = hashmap_lookup__Key_int(m, key)
    _ = previous
    _ = index
    _ = hash
    if !found {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var version uint64 = m.membershipVersion
    var value int = update(previous)
    if version != m.membershipVersion {
        hashmap_set__Key_int(m, key, value)
        return _goml_Option__isize{
            _tag: 1,
            _p0: value,
        }
    }
    m.buckets[hash][index].value = value
    return _goml_Option__isize{
        _tag: 1,
        _p0: value,
    }
}

func hashmap_remove_value__Key_int(m *_goml_map_Key_int, key _goml_Key) _goml_Option__isize {
    var previous int
    var found bool
    var index int
    var hash uint64
    previous, found, index, hash = hashmap_lookup__Key_int(m, key)
    _ = previous
    _ = index
    _ = hash
    if !found {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var zero _goml_entry_Key_int
    m.buckets[hash][index] = zero
    m.len = m.len - 1
    m.membershipVersion = m.membershipVersion + 1
    return _goml_Option__isize{
        _tag: 1,
        _p0: previous,
    }
}

func hashmap_set__Key_int(m *_goml_map_Key_int, key _goml_Key, value int) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Key_hash(key)
    var bucket []_goml_entry_Key_int = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_Key_int = bucket[i]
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
        bucket[reuse_index] = _goml_entry_Key_int{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_Key_int{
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

func hashmap_lookup__string_int(m *_goml_map_string_int, key string) (int, bool, int, uint64) {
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
    var entry _goml_entry_string_int = m.entries[index]
    if entry.active {
        return entry.value, true, index, 0
    }
    var zero int
    return zero, false, index, 0
}

func hashmap_get__string_int(m *_goml_map_string_int, key string) _goml_Option__isize {
    var value int
    var ok bool
    value, ok, _, _ = hashmap_lookup__string_int(m, key)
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

func hashmap_insert__string_int(m *_goml_map_string_int, key string, value int) _goml_Option__isize {
    var previous int
    var found bool
    var index int
    var hash uint64
    previous, found, index, hash = hashmap_lookup__string_int(m, key)
    _ = previous
    _ = index
    _ = hash
    if found {
        m.entries[index].value = value
        return _goml_Option__isize{
            _tag: 1,
            _p0: previous,
        }
    }
    if m == nil {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    if index >= 0 {
        m.entries[index] = _goml_entry_string_int{
            active: true,
            key: key,
            value: value,
        }
    } else {
        index = len(m.entries)
        m.indices[key] = index
        m.entries = append(m.entries, _goml_entry_string_int{
            active: true,
            key: key,
            value: value,
        })
    }
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return _goml_Option__isize{
        _tag: 0,
    }
}

func hashmap_update__string_int(m *_goml_map_string_int, key string, update func(int) int) _goml_Option__isize {
    var previous int
    var found bool
    var index int
    var hash uint64
    previous, found, index, hash = hashmap_lookup__string_int(m, key)
    _ = previous
    _ = index
    _ = hash
    if !found {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var version uint64 = m.membershipVersion
    var value int = update(previous)
    if version != m.membershipVersion {
        hashmap_set__string_int(m, key, value)
        return _goml_Option__isize{
            _tag: 1,
            _p0: value,
        }
    }
    m.entries[index].value = value
    return _goml_Option__isize{
        _tag: 1,
        _p0: value,
    }
}

func hashmap_remove_value__string_int(m *_goml_map_string_int, key string) _goml_Option__isize {
    var previous int
    var found bool
    var index int
    var hash uint64
    previous, found, index, hash = hashmap_lookup__string_int(m, key)
    _ = previous
    _ = index
    _ = hash
    if !found {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var zero _goml_entry_string_int
    m.entries[index] = zero
    m.len = m.len - 1
    m.membershipVersion = m.membershipVersion + 1
    return _goml_Option__isize{
        _tag: 1,
        _p0: previous,
    }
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

type _goml_Tuple2_Key_int struct {
    _0 _goml_Key
    _1 int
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

type _goml_Key struct {
    value int
    hashes *_goml_ref_int
}

type _goml_HashMapEntry__Key__isize struct {
    values *_goml_map_Key_int
    key _goml_Key
}

type _goml_HashMapEntry__string__isize struct {
    values *_goml_map_string_int
    key string
}

type closure_env_main_0 struct {
    created *_goml_ref_int
}

type closure_env_main_1 struct {
    created *_goml_ref_int
}

type closure_env_main_2 struct {}

type closure_env_main_3 struct {}

type closure_env_HashMapEntry_Key_isize_remove_entry_0 struct {
    self _goml_HashMapEntry__Key__isize
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Option__tuple_Key_and_isize struct {
    _p0 _goml_Tuple2_Key_int
    _tag uint8
}

func _goml_PartialEq_Key_eq(self _goml_Key, other _goml_Key) bool {
    var t0 int = self.value
    var t1 int = other.value
    var t2 bool = t0 == t1
    return t2
}

func _goml_Hash_Key_hash(self _goml_Key) uint64 {
    var t0 *_goml_ref_int = self.hashes
    var t1 *_goml_ref_int = self.hashes
    var t2 int
    var t5 int = ref_get__int(t1)
    t2 = t5
    var t3 int = t2 + 1
    ref_set__int(t0, t3)
    return 7
}

func key(value int, hashes *_goml_ref_int) _goml_Key {
    var t0 _goml_Key = _goml_Key{
        value: value,
        hashes: hashes,
    }
    return t0
}

func main0() struct{} {
    var hashes *_goml_ref_int = _goml_Ref_isize_new(0)
    var created *_goml_ref_int = _goml_Ref_isize_new(0)
    var map_ *_goml_map_Key_int = _goml_HashMap_Key_isize_new()
    var t0 _goml_Key = key(1, hashes)
    var t1 _goml_HashMapEntry__Key__isize = _goml_HashMap_Key_isize_entry(map_, t0)
    var t2 closure_env_main_0 = closure_env_main_0{
        created: created,
    }
    var t3 func() int = func() int {
        return closure_main_0_apply(t2)
    }
    var t4 int = _goml_HashMapEntry_Key_isize_or_insert_with(t1, t3)
    println__T_isize(t4)
    var t5 int = _goml_Ref_isize_get(hashes)
    println__T_isize(t5)
    _goml_Ref_isize_set(hashes, 0)
    var t6 _goml_Key = key(1, hashes)
    var t7 _goml_HashMapEntry__Key__isize = _goml_HashMap_Key_isize_entry(map_, t6)
    var t8 closure_env_main_1 = closure_env_main_1{
        created: created,
    }
    var t9 func() int = func() int {
        return closure_main_1_apply(t8)
    }
    var t10 int = _goml_HashMapEntry_Key_isize_or_insert_with(t7, t9)
    println__T_isize(t10)
    var t11 int = _goml_Ref_isize_get(hashes)
    println__T_isize(t11)
    var t12 int = _goml_Ref_isize_get(created)
    println__T_isize(t12)
    _goml_Ref_isize_set(hashes, 0)
    var t13 _goml_Key = key(1, hashes)
    var t14 _goml_HashMapEntry__Key__isize = _goml_HashMap_Key_isize_entry(map_, t13)
    var t15 closure_env_main_2 = closure_env_main_2{}
    var t16 func(int) int = func(p0 int) int {
        return closure_main_2_apply(t15, p0)
    }
    var t17 _goml_Option__isize = _goml_HashMapEntry_Key_isize_update(t14, t16)
    var t18 int = _goml_Option_isize_unwrap_or(t17, -1)
    println__T_isize(t18)
    var t19 int = _goml_Ref_isize_get(hashes)
    println__T_isize(t19)
    _goml_Ref_isize_set(hashes, 0)
    var t20 _goml_Key = key(1, hashes)
    var t21 _goml_HashMapEntry__Key__isize = _goml_HashMap_Key_isize_entry(map_, t20)
    var t22 _goml_Option__tuple_Key_and_isize = _goml_HashMapEntry_Key_isize_remove_entry(t21)
    var t23 _goml_Key = key(0, hashes)
    var t24 _goml_Tuple2_Key_int = _goml_Tuple2_Key_int{
        _0: t23,
        _1: -1,
    }
    var t25 _goml_Tuple2_Key_int = _goml_Option_Key_isize_unwrap_or(t22, t24)
    var t26 int = t25._1
    println__T_isize(t26)
    var t27 int
    var t64 int = ref_get__int(hashes)
    t27 = t64
    var t62 string = _goml_ToString_isize_to_string(t27)
    _goml_runtime_core_string_println(t62)
    var t28 int
    var t61 int = hashmap_len__Key_int(map_)
    t28 = t61
    var t59 string = _goml_ToString_isize_to_string(t28)
    _goml_runtime_core_string_println(t59)
    var native *_goml_map_string_int
    var t58 *_goml_map_string_int = hashmap_new__string_int()
    native = t58
    var t29 _goml_Option__isize
    var key_3 string = "answer"
    var value int = 41
    var t57 _goml_Option__isize = hashmap_insert__string_int(native, key_3, value)
    t29 = t57
    var t30 bool
    var t55 bool = _goml_Option_isize_is_some(t29)
    var t56 bool = !t55
    t30 = t56
    var t53 string = _goml_ToString_bool_to_string(t30)
    _goml_runtime_core_string_println(t53)
    var t31 _goml_HashMapEntry__string__isize
    var key_2 string = "answer"
    var t52 _goml_HashMapEntry__string__isize = _goml_HashMapEntry__string__isize{
        values: native,
        key: key_2,
    }
    t31 = t52
    var t32 closure_env_main_3 = closure_env_main_3{}
    var t33 func(int) int = func(p0 int) int {
        return closure_main_3_apply(t32, p0)
    }
    var t34 _goml_HashMapEntry__string__isize
    var t49 *_goml_map_string_int = t31.values
    var t50 string = t31.key
    _goml_HashMap_string_isize_update(t49, t50, t33)
    t34 = t31
    var t35 _goml_Option__isize
    var t46 *_goml_map_string_int = t34.values
    var t47 string = t34.key
    var t48 _goml_Option__isize = _goml_HashMap_string_isize_get(t46, t47)
    t35 = t48
    var t36 int
    var fallback_1 int = 0
    switch t35._tag {
    case 0:
        t36 = fallback_1
    case 1:
        var t45 int = t35._p0
        t36 = t45
    default:
        panic("non-exhaustive match")
    }
    var t43 string = _goml_ToString_isize_to_string(t36)
    _goml_runtime_core_string_println(t43)
    var t37 _goml_Option__isize
    var key_1 string = "answer"
    var t42 _goml_Option__isize = hashmap_remove_value__string_int(native, key_1)
    t37 = t42
    var t38 int
    var fallback int = 0
    switch t37._tag {
    case 0:
        t38 = fallback
    case 1:
        var t41 int = t37._p0
        t38 = t41
    default:
        panic("non-exhaustive match")
    }
    var t39 string = _goml_ToString_isize_to_string(t38)
    _goml_runtime_core_string_println(t39)
    return struct{}{}
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    var t0 int = ref_get__int(self)
    return t0
}

func _goml_Ref_isize_set(self *_goml_ref_int, value int) struct{} {
    ref_set__int(self, value)
    return struct{}{}
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    var t0 *_goml_ref_int = ref__int(value)
    return t0
}

func _goml_HashMap_Key_isize_new() *_goml_map_Key_int {
    var t0 *_goml_map_Key_int = hashmap_new__Key_int()
    return t0
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_HashMap_Key_isize_entry(self *_goml_map_Key_int, key_1 _goml_Key) _goml_HashMapEntry__Key__isize {
    var t0 _goml_HashMapEntry__Key__isize = _goml_HashMapEntry__Key__isize{
        values: self,
        key: key_1,
    }
    return t0
}

func _goml_HashMapEntry_Key_isize_or_insert_with(self _goml_HashMapEntry__Key__isize, create func() int) int {
    var t0 *_goml_map_Key_int = self.values
    var t1 _goml_Key = self.key
    var t2 int = hashmap_get_or_insert_with__Key_int(t0, t1, create)
    return t2
}

func _goml_HashMapEntry_Key_isize_update(self _goml_HashMapEntry__Key__isize, update func(int) int) _goml_Option__isize {
    var t0 *_goml_map_Key_int = self.values
    var t1 _goml_Key = self.key
    var t2 _goml_Option__isize = hashmap_update__Key_int(t0, t1, update)
    return t2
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

func _goml_HashMapEntry_Key_isize_remove_entry(self _goml_HashMapEntry__Key__isize) _goml_Option__tuple_Key_and_isize {
    var t0 _goml_Option__isize
    var t6 *_goml_map_Key_int = self.values
    var t7 _goml_Key = self.key
    var t8 _goml_Option__isize = _goml_HashMap_Key_isize_remove_value(t6, t7)
    t0 = t8
    var t1 closure_env_HashMapEntry_Key_isize_remove_entry_0 = closure_env_HashMapEntry_Key_isize_remove_entry_0{
        self: self,
    }
    var t2 func(int) _goml_Tuple2_Key_int = func(p0 int) _goml_Tuple2_Key_int {
        return closure_HashMapEntry_Key_isize_remove_entry_0_apply(t1, p0)
    }
    switch t0._tag {
    case 0:
        return _goml_Option__tuple_Key_and_isize{
            _tag: 0,
        }
    case 1:
        var t3 int = t0._p0
        var t4 _goml_Tuple2_Key_int = t2(t3)
        var t5 _goml_Option__tuple_Key_and_isize = _goml_Option__tuple_Key_and_isize{
            _p0: t4,
            _tag: 1,
        }
        return t5
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Option_Key_isize_unwrap_or(self _goml_Option__tuple_Key_and_isize, fallback _goml_Tuple2_Key_int) _goml_Tuple2_Key_int {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 _goml_Tuple2_Key_int = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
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

func _goml_Option_isize_is_some(self _goml_Option__isize) bool {
    switch self._tag {
    case 0:
        return false
    case 1:
        return true
    default:
        panic("non-exhaustive match")
    }
}

func _goml_HashMap_string_isize_update(self *_goml_map_string_int, key_1 string, update func(int) int) _goml_Option__isize {
    var t0 _goml_Option__isize = hashmap_update__string_int(self, key_1, update)
    return t0
}

func _goml_HashMap_string_isize_get(self *_goml_map_string_int, key_1 string) _goml_Option__isize {
    var t0 _goml_Option__isize = hashmap_get__string_int(self, key_1)
    return t0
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

func _goml_HashMap_Key_isize_remove_value(self *_goml_map_Key_int, key_1 _goml_Key) _goml_Option__isize {
    var t0 _goml_Option__isize = hashmap_remove_value__Key_int(self, key_1)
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

func closure_main_0_apply(env closure_env_main_0) int {
    var created *_goml_ref_int = env.created
    var t0 int
    var t3 int = ref_get__int(created)
    t0 = t3
    var t1 int = t0 + 1
    ref_set__int(created, t1)
    return 10
}

func closure_main_1_apply(env closure_env_main_1) int {
    var created *_goml_ref_int = env.created
    var t0 int
    var t3 int = ref_get__int(created)
    t0 = t3
    var t1 int = t0 + 1
    ref_set__int(created, t1)
    return 99
}

func closure_main_2_apply(env closure_env_main_2, value int) int {
    var t0 int = value + 5
    return t0
}

func closure_main_3_apply(env closure_env_main_3, value int) int {
    var t0 int = value + 1
    return t0
}

func closure_HashMapEntry_Key_isize_remove_entry_0_apply(env closure_env_HashMapEntry_Key_isize_remove_entry_0, value int) _goml_Tuple2_Key_int {
    var t0 _goml_Key = env.self.key
    var t1 _goml_Tuple2_Key_int = _goml_Tuple2_Key_int{
        _0: t0,
        _1: value,
    }
    return t1
}

func main() {
    main0()
}
