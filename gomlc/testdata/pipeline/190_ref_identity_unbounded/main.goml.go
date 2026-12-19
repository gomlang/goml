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

type _goml_ref_Node struct {
    value _goml_Node
}

func ref__Node(value _goml_Node) *_goml_ref_Node {
    return &_goml_ref_Node{
        value: value,
    }
}

func ref_set__Node(reference *_goml_ref_Node, value _goml_Node) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__Node(a *_goml_ref_Node, b *_goml_ref_Node) bool {
    return a == b
}

func ptr_hash__Node(reference *_goml_ref_Node) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
}

type _goml_entry_8Ptr_Node_string struct {
    active bool
    key *_goml_ref_Node
    value string
}

type _goml_map_8Ptr_Node_string struct {
    buckets map[uint64][]_goml_entry_8Ptr_Node_string
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__8Ptr_Node_string() *_goml_map_8Ptr_Node_string {
    return &_goml_map_8Ptr_Node_string{
        buckets: make(map[uint64][]_goml_entry_8Ptr_Node_string),
        len: 0,
        hashes: nil,
    }
}

func hashmap_len__8Ptr_Node_string(m *_goml_map_8Ptr_Node_string) int {
    if m == nil {
        return 0
    }
    return m.len
}

func hashmap_lookup__8Ptr_Node_string(m *_goml_map_8Ptr_Node_string, key *_goml_ref_Node) (string, bool, int, uint64) {
    if m == nil {
        var zero string
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Ref_Node_hash(key)
    var bucket []_goml_entry_8Ptr_Node_string = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_8Ptr_Node_string = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Node_eq(entry.key, key) {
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

func hashmap_get__8Ptr_Node_string(m *_goml_map_8Ptr_Node_string, key *_goml_ref_Node) _goml_Option__string {
    var value string
    var ok bool
    value, ok, _, _ = hashmap_lookup__8Ptr_Node_string(m, key)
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

func hashmap_set__8Ptr_Node_string(m *_goml_map_8Ptr_Node_string, key *_goml_ref_Node, value string) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Ref_Node_hash(key)
    var bucket []_goml_entry_8Ptr_Node_string = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_8Ptr_Node_string = bucket[i]
        if entry.active && _goml_PartialEq_Ref_Node_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_8Ptr_Node_string{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_8Ptr_Node_string{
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

type _goml_Node struct {
    value int32
}

type _goml_Ordering uint8

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

func print_lookup(map_ *_goml_map_8Ptr_Node_string, key *_goml_ref_Node) struct{} {
    var t0 _goml_Option__string
    var t6 _goml_Option__string = hashmap_get__8Ptr_Node_string(map_, key)
    t0 = t6
    switch t0._tag {
    case 0:
        var value string = "missing"
        var t1 string = _goml_ToString_string_to_string(value)
        _goml_runtime_core_string_println(t1)
        return struct{}{}
    case 1:
        var t3 string = t0._p0
        var t4 string = _goml_ToString_string_to_string(t3)
        _goml_runtime_core_string_println(t4)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 _goml_Node = _goml_Node{
        value: 1,
    }
    var first *_goml_ref_Node = _goml_Ref_Node_new(t0)
    var t1 _goml_Node = _goml_Node{
        value: 1,
    }
    var distinct *_goml_ref_Node = _goml_Ref_Node_new(t1)
    var t2 bool = _goml_PartialEq_Ref_Node_eq(first, first)
    println__T_bool(t2)
    var t3 bool = _goml_PartialEq_Ref_Node_eq(first, distinct)
    println__T_bool(t3)
    var t4 uint64 = _goml_Hash_Ref_Node_hash(first)
    var t5 uint64 = _goml_Hash_Ref_Node_hash(first)
    var t6 bool = t4 == t5
    var t32 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t32)
    var map_ *_goml_map_8Ptr_Node_string
    var t31 *_goml_map_8Ptr_Node_string = hashmap_new__8Ptr_Node_string()
    map_ = t31
    var value_1 string = "first"
    hashmap_set__8Ptr_Node_string(map_, first, value_1)
    print_lookup(map_, first)
    var t26 _goml_Option__string = _goml_HashMap_Ref_Node_string_get(map_, distinct)
    switch t26._tag {
    case 0:
        println__T_string("missing")
    case 1:
        var t28 string = t26._p0
        println__T_string(t28)
    default:
        panic("non-exhaustive match")
    }
    var t7 _goml_Node = _goml_Node{
        value: 2,
    }
    ref_set__Node(first, t7)
    var t21 _goml_Option__string = _goml_HashMap_Ref_Node_string_get(map_, first)
    switch t21._tag {
    case 0:
        println__T_string("missing")
    case 1:
        var t23 string = t21._p0
        println__T_string(t23)
    default:
        panic("non-exhaustive match")
    }
    var value string = "distinct"
    hashmap_set__8Ptr_Node_string(map_, distinct, value)
    var t8 int
    var t19 int = hashmap_len__8Ptr_Node_string(map_)
    t8 = t19
    var t17 string = _goml_ToString_isize_to_string(t8)
    _goml_runtime_core_string_println(t17)
    var t13 _goml_Option__string = _goml_HashMap_Ref_Node_string_get(map_, first)
    switch t13._tag {
    case 0:
        println__T_string("missing")
    case 1:
        var t15 string = t13._p0
        println__T_string(t15)
    default:
        panic("non-exhaustive match")
    }
    var t9 _goml_Option__string = _goml_HashMap_Ref_Node_string_get(map_, distinct)
    switch t9._tag {
    case 0:
        println__T_string("missing")
        return struct{}{}
    case 1:
        var t11 string = t9._p0
        println__T_string(t11)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func _goml_HashMap_Ref_Node_string_get(self *_goml_map_8Ptr_Node_string, key *_goml_ref_Node) _goml_Option__string {
    var t0 _goml_Option__string = hashmap_get__8Ptr_Node_string(self, key)
    return t0
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Ref_Node_new(value _goml_Node) *_goml_ref_Node {
    var t0 *_goml_ref_Node = ref__Node(value)
    return t0
}

func println__T_bool(value bool) struct{} {
    var t0 string
    var t2 string = _goml_runtime_core_bool_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_PartialEq_Ref_Node_eq(self *_goml_ref_Node, other *_goml_ref_Node) bool {
    var t0 bool = ptr_eq__Node(self, other)
    return t0
}

func _goml_Hash_Ref_Node_hash(self *_goml_ref_Node) uint64 {
    var t0 uint64 = ptr_hash__Node(self)
    return t0
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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
