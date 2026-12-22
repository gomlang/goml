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

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_get(s string, i int) rune {
    return rune(s[i])
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_byte_slice(s string, start int, end int) string {
    return s[start:end]
}

func _goml_runtime_core_string_to_bytes(s string) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: []byte(s),
    }
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_char_to_string(x rune) string {
    return string(x)
}

func _goml_runtime_core_char_from_uint32(value uint32) _goml_Tuple2_bool_char {
    return _goml_Tuple2_bool_char{
        _0: true,
        _1: rune(value),
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint8 struct {
    items []uint8
}

func vec_new__uint8() *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: nil,
    }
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

type _goml_vec_string struct {
    items []string
}

func vec_with_capacity__string(capacity int) *_goml_vec_string {
    return &_goml_vec_string{
        items: make([]string, 0, capacity),
    }
}

func vec_push__string(vec *_goml_vec_string, elem string) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__string(vec *_goml_vec_string, index int) string {
    return vec.items[index]
}

func vec_len__string(vec *_goml_vec_string) int {
    return int(len(vec.items))
}

func vec_capacity__string(vec *_goml_vec_string) int {
    return int(cap(vec.items))
}

type _goml_vec_int32 struct {
    items []int32
}

func vec_with_capacity__int32(capacity int) *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: make([]int32, 0, capacity),
    }
}

func vec_push__int32(vec *_goml_vec_int32, elem int32) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__int32(vec *_goml_vec_int32, index int) int32 {
    return vec.items[index]
}

func vec_set__int32(vec *_goml_vec_int32, index int, value int32) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__int32(vec *_goml_vec_int32) int {
    return int(len(vec.items))
}

func vec_capacity__int32(vec *_goml_vec_int32) int {
    return int(cap(vec.items))
}

func vec_reserve__int32(vec *_goml_vec_int32, additional int) struct{} {
    if additional < 0 {
        panic("negative vector capacity")
    }
    var length int = len(vec.items)
    var required int = length + additional
    if required < length {
        panic("vector capacity overflow")
    }
    if required > cap(vec.items) {
        var next_capacity int = cap(vec.items) * 2
        if next_capacity < required {
            next_capacity = required
        }
        var next_items []int32 = make([]int32, length, next_capacity)
        copy(next_items, vec.items)
        vec.items = next_items
    }
    return struct{}{}
}

func vec_truncate__int32(vec *_goml_vec_int32, new_len int) struct{} {
    if new_len < 0 {
        panic("negative vector length")
    }
    if new_len < int(len(vec.items)) {
        clear(vec.items[new_len:int(len(vec.items))])
        vec.items = vec.items[0:new_len]
    }
    return struct{}{}
}

type _goml_vec_Tuple2_string_int32 struct {
    items []_goml_Tuple2_string_int32
}

func vec_get__Tuple2_string_int32(vec *_goml_vec_Tuple2_string_int32, index int) _goml_Tuple2_string_int32 {
    return vec.items[index]
}

func vec_len__Tuple2_string_int32(vec *_goml_vec_Tuple2_string_int32) int {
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

type _goml_ref_bool struct {
    value bool
}

func ref__bool(value bool) *_goml_ref_bool {
    return &_goml_ref_bool{
        value: value,
    }
}

func ref_get__bool(reference *_goml_ref_bool) bool {
    return reference.value
}

func ref_set__bool(reference *_goml_ref_bool, value bool) struct{} {
    reference.value = value
    return struct{}{}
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

func hashmap_remove__string_int32(m *_goml_map_string_int32, key string) struct{} {
    if m == nil {
        return struct{}{}
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if !found {
        return struct{}{}
    }
    var entry _goml_entry_string_int32 = m.entries[index]
    if !entry.active {
        return struct{}{}
    }
    var zero _goml_entry_string_int32
    m.entries[index] = zero
    m.len = m.len - 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

func hashmap_entries__string_int32(m *_goml_map_string_int32) *_goml_vec_Tuple2_string_int32 {
    var result []_goml_Tuple2_string_int32
    if m == nil {
        return &_goml_vec_Tuple2_string_int32{
            items: result,
        }
    }
    for _, entry := range m.entries {
        if entry.active {
            result = append(result, _goml_Tuple2_string_int32{
                _0: entry.key,
                _1: entry.value,
            })
        }
    }
    return &_goml_vec_Tuple2_string_int32{
        items: result,
    }
}

type _goml_Tuple2_int_char struct {
    _0 int
    _1 rune
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_Tuple2_string_int32 struct {
    _0 string
    _1 int32
}

type _goml_Tuple2_char_int struct {
    _0 rune
    _1 int
}

type _goml_Tuple3_bool_char_int struct {
    _0 bool
    _1 rune
    _2 int
}

type _goml_Tuple2_bool_char struct {
    _0 bool
    _1 rune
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

type _goml_FnIterator__char struct {
    next_fn func() _goml_Option__char
}

type _goml_FnIterator__tuple_isize_and_char struct {
    next_fn func() _goml_Option__tuple_isize_and_char
}

type closure_env_string_chars_0 struct {
    self string
    index *_goml_ref_int
}

type closure_env_string_char_indices_0 struct {
    index *_goml_ref_int
    self string
}

type _goml_Ordering uint8

type _goml_Option__char uint64

type _goml_Option__tuple_isize_and_char struct {
    _p0 _goml_Tuple2_int_char
    _tag uint8
}

type _goml_Option__tuple_char_and_isize struct {
    _p0 _goml_Tuple2_char_int
    _tag uint8
}

type _goml_Option__i32 uint64

func print_chars(value string) struct{} {
    var t0 _goml_FnIterator__char
    var index *_goml_ref_int = ref__int(0)
    var t6 closure_env_string_chars_0 = closure_env_string_chars_0{
        self: value,
        index: index,
    }
    var t7 func() _goml_Option__char = func() _goml_Option__char {
        return closure_string_chars_0_apply(t6)
    }
    t0 = _goml_FnIterator_char_from_fn(t7)
    var for_iter _goml_FnIterator__char = t0
    Loop_loop0:
    for {
        var for_next _goml_Option__char
        var t4 func() _goml_Option__char = for_iter.next_fn
        for_next = t4()
        if for_next != _goml_Option__char(0) {
            var t1 rune = rune(uint64(for_next) - 1)
            var t2 string = _goml_ToString_char_to_string(t1)
            _goml_runtime_core_string_println(t2)
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func print_char_indices(value string) struct{} {
    var t0 _goml_FnIterator__tuple_isize_and_char
    var index *_goml_ref_int = ref__int(0)
    var t14 closure_env_string_char_indices_0 = closure_env_string_char_indices_0{
        index: index,
        self: value,
    }
    var t15 func() _goml_Option__tuple_isize_and_char = func() _goml_Option__tuple_isize_and_char {
        return closure_string_char_indices_0_apply(t14)
    }
    t0 = _goml_FnIterator_isize_char_from_fn(t15)
    var for_iter _goml_FnIterator__tuple_isize_and_char = t0
    Loop_loop0:
    for {
        var for_next _goml_Option__tuple_isize_and_char
        var t12 func() _goml_Option__tuple_isize_and_char = for_iter.next_fn
        for_next = t12()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t1 _goml_Tuple2_int_char = for_next._p0
            var t2 int = t1._0
            var t3 rune = t1._1
            var t4 string = __goml_builtin_int_to_string(t2)
            var t5 string = t4 + ":"
            var t6 string = char_to_string_1(t3)
            var t7 string = t5 + t6
            var t8 string = _goml_ToString_string_to_string(t7)
            _goml_runtime_core_string_println(t8)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return struct{}{}
}

func main0() struct{} {
    var value string = "a你好😀z"
    var t0 int = string_byte_len(value)
    println__T_isize(t0)
    var t1 int = string_len(value)
    println__T_isize(t1)
    var t2 rune = string_get(value, 0)
    println__T_char(t2)
    var t3 rune = string_get(value, 1)
    println__T_char(t3)
    var t4 rune = string_get(value, 4)
    println__T_char(t4)
    var t5 rune = string_get(value, 7)
    println__T_char(t5)
    var t6 rune = string_get(value, 11)
    println__T_char(t6)
    var t7 bool = string_is_char_boundary(value, 0)
    println__T_bool(t7)
    var t8 bool = string_is_char_boundary(value, 2)
    println__T_bool(t8)
    var t9 bool = string_is_char_boundary(value, 7)
    println__T_bool(t9)
    var t10 bool = string_is_char_boundary(value, 12)
    println__T_bool(t10)
    var t11 string = string_byte_slice(value, 1, 7)
    println__T_string(t11)
    var t12 _goml_Option__tuple_char_and_isize = string_decode_at(value, 7)
    switch t12._tag {
    case 0:
        var value_8 string = "missing"
        var t79 string = _goml_ToString_string_to_string(value_8)
        _goml_runtime_core_string_println(t79)
    case 1:
        var t81 _goml_Tuple2_char_int = t12._p0
        var t82 rune = t81._0
        var t83 int = t81._1
        var t86 string = _goml_ToString_char_to_string(t82)
        _goml_runtime_core_string_println(t86)
        var t84 string = _goml_ToString_isize_to_string(t83)
        _goml_runtime_core_string_println(t84)
    default:
        panic("non-exhaustive match")
    }
    print_chars(value)
    print_char_indices(value)
    var bytes *_goml_vec_uint8 = string_to_bytes(value)
    var t13 int = _goml_Vec_u8_len(bytes)
    println__T_isize(t13)
    var t14 uint8 = _goml_Vec_u8_get(bytes, 0)
    println__T_u8(t14)
    var t15 uint8 = _goml_Vec_u8_get(bytes, 1)
    println__T_u8(t15)
    var t16 _goml_Tuple2_bool_string = string_from_utf8(bytes)
    var t17 bool = t16._0
    var t18 string = t16._1
    println__T_bool(t17)
    println__T_string(t18)
    var invalid *_goml_vec_uint8 = _goml_Vec_u8_new()
    _goml_Vec_u8_push(invalid, 255)
    _goml_Vec_u8_push(invalid, 254)
    var t19 _goml_Tuple2_bool_string = string_from_utf8(invalid)
    var t20 bool = t19._0
    var t21 string = t19._1
    println__T_bool(t20)
    var t22 bool = t21 == ""
    println__T_bool(t22)
    var parts *_goml_vec_string = _goml_Vec_string_with_capacity(3)
    _goml_Vec_string_push(parts, "hello")
    _goml_Vec_string_push(parts, "，")
    _goml_Vec_string_push(parts, "世界")
    var t23 int = _goml_Vec_string_capacity(parts)
    var t24 bool = t23 >= 3
    println__T_bool(t24)
    var t25 string = string_concat(parts)
    println__T_string(t25)
    var values *_goml_vec_int32 = _goml_Vec_i32_with_capacity(1)
    var t26 int = _goml_Vec_i32_len(values)
    println__T_isize(t26)
    var t27 int = _goml_Vec_i32_capacity(values)
    var t28 bool = t27 >= 1
    println__T_bool(t28)
    _goml_Vec_i32_reserve(values, 100)
    var t29 int = _goml_Vec_i32_capacity(values)
    var t30 bool = t29 >= 100
    println__T_bool(t30)
    _goml_Vec_i32_push(values, 1)
    _goml_Vec_i32_push(values, 2)
    _goml_Vec_i32_push(values, 3)
    _goml_Vec_i32_insert(values, 1, 9)
    var t31 int = _goml_Vec_i32_len(values)
    println__T_isize(t31)
    var t32 int32 = _goml_Vec_i32_remove(values, 2)
    println__T_i32(t32)
    var t33 int32 = _goml_Vec_i32_swap_remove(values, 0)
    println__T_i32(t33)
    _goml_Vec_i32_reverse(values)
    var t34 int32 = _goml_Vec_i32_get(values, 0)
    println__T_i32(t34)
    var t35 int32 = _goml_Vec_i32_get(values, 1)
    println__T_i32(t35)
    var t36 _goml_Option__i32 = _goml_Vec_i32_last(values)
    if t36 != _goml_Option__i32(0) {
        var t76 int32 = int32(int64(uint64(t36) - 1) - 2147483648)
        var t77 string = _goml_ToString_i32_to_string(t76)
        _goml_runtime_core_string_println(t77)
    } else {
        var value_7 int = -1
        var t74 string = _goml_ToString_isize_to_string(value_7)
        _goml_runtime_core_string_println(t74)
    }
    var t37 _goml_Option__i32 = _goml_Vec_i32_pop(values)
    if t37 != _goml_Option__i32(0) {
        var t71 int32 = int32(int64(uint64(t37) - 1) - 2147483648)
        var t72 string = _goml_ToString_i32_to_string(t71)
        _goml_runtime_core_string_println(t72)
    } else {
        var value_6 int = -1
        var t69 string = _goml_ToString_isize_to_string(value_6)
        _goml_runtime_core_string_println(t69)
    }
    _goml_Vec_i32_truncate(values, 0)
    var t38 bool = _goml_Vec_i32_is_empty(values)
    println__T_bool(t38)
    _goml_Vec_i32_push(values, 42)
    _goml_Vec_i32_clear(values)
    var t39 int = _goml_Vec_i32_len(values)
    println__T_isize(t39)
    var map_ *_goml_map_string_int32 = _goml_HashMap_string_i32_new()
    _goml_HashMap_string_i32_set(map_, "a", 1)
    _goml_HashMap_string_i32_set(map_, "b", 2)
    var entries *_goml_vec_Tuple2_string_int32 = _goml_HashMap_string_i32_entries(map_)
    var t40 int = _goml_Vec_string_i32_len(entries)
    println__T_isize(t40)
    var key_1 string = "c"
    var value_5 int32 = 3
    hashmap_set__string_int32(map_, key_1, value_5)
    var key string = "a"
    hashmap_remove__string_int32(map_, key)
    var t41 int = vec_len__Tuple2_string_int32(entries)
    var t64 string = _goml_ToString_isize_to_string(t41)
    _goml_runtime_core_string_println(t64)
    var seen_a *_goml_ref_bool
    var value_4 bool = false
    seen_a = ref__bool(value_4)
    var seen_b *_goml_ref_bool
    var value_3 bool = false
    seen_b = ref__bool(value_3)
    var for_limit int = vec_len__Tuple2_string_int32(entries)
    var for_index int = 0
    for for_index < for_limit {
        var for_item _goml_Tuple2_string_int32 = vec_get__Tuple2_string_int32(entries, for_index)
        for_index = for_index + 1
        var t52 string = for_item._0
        var t53 int32 = for_item._1
        var t54 bool = t52 == "a"
        var t55 bool
        if t54 {
            t55 = t53 == 1
        } else {
            t55 = false
        }
        if t55 {
            var value_1 bool = true
            ref_set__bool(seen_a, value_1)
            continue
        }
        var t57 bool = t52 == "b"
        var t58 bool
        if t57 {
            t58 = t53 == 2
        } else {
            t58 = false
        }
        if t58 {
            var value_2 bool = true
            ref_set__bool(seen_b, value_2)
            continue
        } else {
            continue
        }
    }
    var t42 bool = ref_get__bool(seen_a)
    var t47 string = _goml_ToString_bool_to_string(t42)
    _goml_runtime_core_string_println(t47)
    var t43 bool = ref_get__bool(seen_b)
    var t44 string = _goml_ToString_bool_to_string(t43)
    _goml_runtime_core_string_println(t44)
    return struct{}{}
}

func println__T_char(value rune) struct{} {
    var t0 string = char_to_string_1(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string = __goml_builtin_int_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func string_byte_len(self string) int {
    return _goml_runtime_core_string_len(self)
}

func string_len(self string) int {
    return _goml_runtime_core_string_len(self)
}

func string_get(self string, index int) rune {
    var t0 _goml_Tuple3_bool_char_int = string_decode_utf8_at(self, index)
    var t1 bool = t0._0
    var t2 rune = t0._1
    if t1 {
        return t2
    } else {
        return _goml_runtime_core_string_get("", -1)
    }
}

func println__T_bool(value bool) struct{} {
    var t0 string = _goml_runtime_core_bool_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func string_is_char_boundary(self string, index int) bool {
    return string_is_char_boundary_1(self, index)
}

func string_byte_slice(self string, start int, end int) string {
    var t0 bool = string_is_char_boundary_1(self, start)
    var t1 bool
    if t0 {
        t1 = string_is_char_boundary_1(self, end)
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_string_byte_slice(self, start, end)
    } else {
        return _goml_runtime_core_string_byte_slice(self, -1, -1)
    }
}

func string_decode_at(self string, index int) _goml_Option__tuple_char_and_isize {
    var t0 _goml_Tuple3_bool_char_int = string_decode_utf8_at(self, index)
    var t1 bool = t0._0
    var t2 rune = t0._1
    var t3 int = t0._2
    if t1 {
        var t4 _goml_Tuple2_char_int = _goml_Tuple2_char_int{
            _0: t2,
            _1: t3,
        }
        return _goml_Option__tuple_char_and_isize{
            _p0: t4,
            _tag: 1,
        }
    } else {
        return _goml_Option__tuple_char_and_isize{
            _tag: 0,
        }
    }
}

func string_to_bytes(self string) *_goml_vec_uint8 {
    return _goml_runtime_core_string_to_bytes(self)
}

func _goml_Vec_u8_len(self *_goml_vec_uint8) int {
    return vec_len__uint8(self)
}

func println__T_u8(value uint8) struct{} {
    var t0 string = __goml_builtin_uint8_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_u8_get(self *_goml_vec_uint8, index int) uint8 {
    return vec_get__uint8(self, index)
}

func string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t1 string = t0._1
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = _goml_runtime_core_string_len(t1)
        if index < t3 {
            var t5 _goml_Tuple3_bool_char_int = string_decode_utf8_at(t1, index)
            var t6 bool = t5._0
            var t7 int = t5._2
            if t6 {
                index = index + t7
                continue
            } else {
                return _goml_Tuple2_bool_string{
                    _0: false,
                    _1: "",
                }
            }
        } else {
            break Loop_loop0
        }
    }
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: t1,
    }
}

func _goml_Vec_u8_new() *_goml_vec_uint8 {
    return vec_new__uint8()
}

func _goml_Vec_u8_push(self *_goml_vec_uint8, elem uint8) struct{} {
    vec_push__uint8(self, elem)
    return struct{}{}
}

func _goml_Vec_string_with_capacity(capacity int) *_goml_vec_string {
    return vec_with_capacity__string(capacity)
}

func _goml_Vec_string_push(self *_goml_vec_string, elem string) struct{} {
    vec_push__string(self, elem)
    return struct{}{}
}

func _goml_Vec_string_capacity(self *_goml_vec_string) int {
    return vec_capacity__string(self)
}

func string_concat(values *_goml_vec_string) string {
    return __goml_builtin_string_concat(values)
}

func _goml_Vec_i32_with_capacity(capacity int) *_goml_vec_int32 {
    return vec_with_capacity__int32(capacity)
}

func _goml_Vec_i32_len(self *_goml_vec_int32) int {
    return vec_len__int32(self)
}

func _goml_Vec_i32_capacity(self *_goml_vec_int32) int {
    return vec_capacity__int32(self)
}

func _goml_Vec_i32_reserve(self *_goml_vec_int32, additional int) struct{} {
    vec_reserve__int32(self, additional)
    return struct{}{}
}

func _goml_Vec_i32_push(self *_goml_vec_int32, elem int32) struct{} {
    vec_push__int32(self, elem)
    return struct{}{}
}

func _goml_Vec_i32_insert(self *_goml_vec_int32, index int, value int32) struct{} {
    var len_ int = vec_len__int32(self)
    if index == len_ {
        vec_push__int32(self, value)
        return struct{}{}
    }
    vec_get__int32(self, index)
    var t3 int = len_ - 1
    var t4 int32 = vec_get__int32(self, t3)
    vec_push__int32(self, t4)
    var current int = len_ - 1
    for current > index {
        var index_1 int = current
        vec_get__int32(self, index_1)
        var t7 int = current - 1
        var value_1 int32 = vec_get__int32(self, t7)
        vec_set__int32(self, index_1, value_1)
        var compound_old int = current
        var compound_value int = 1
        current = compound_old - compound_value
    }
    vec_get__int32(self, index)
    vec_set__int32(self, index, value)
    return struct{}{}
}

func println__T_i32(value int32) struct{} {
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_i32_remove(self *_goml_vec_int32, index int) int32 {
    var len_ int = vec_len__int32(self)
    var value int32 = vec_get__int32(self, index)
    var current int = index
    Loop_loop0:
    for {
        var t2 int = current + 1
        if t2 < len_ {
            var index_1 int = current
            vec_get__int32(self, index_1)
            var t4 int = current + 1
            var value_1 int32 = vec_get__int32(self, t4)
            vec_set__int32(self, index_1, value_1)
            var compound_old int = current
            var compound_value int = 1
            current = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int = len_ - 1
    vec_truncate__int32(self, t0)
    return value
}

func _goml_Vec_i32_swap_remove(self *_goml_vec_int32, index int) int32 {
    var len_ int = vec_len__int32(self)
    var value int32 = vec_get__int32(self, index)
    var t0 int = index + 1
    if t0 < len_ {
        vec_get__int32(self, index)
        var t4 int = len_ - 1
        var value_1 int32 = vec_get__int32(self, t4)
        vec_set__int32(self, index, value_1)
    }
    var t2 int = len_ - 1
    vec_truncate__int32(self, t2)
    return value
}

func _goml_Vec_i32_reverse(self *_goml_vec_int32) struct{} {
    var left int = 0
    var t0 int = vec_len__int32(self)
    var right int = t0 - 1
    for left < right {
        var value int32 = vec_get__int32(self, left)
        vec_get__int32(self, left)
        var t7 int32 = vec_get__int32(self, right)
        vec_set__int32(self, left, t7)
        vec_get__int32(self, right)
        vec_set__int32(self, right, value)
        var compound_old int = left
        var compound_value int = 1
        left = compound_old + compound_value
        var compound_old_1 int = right
        var compound_value_1 int = 1
        right = compound_old_1 - compound_value_1
    }
    return struct{}{}
}

func _goml_Vec_i32_get(self *_goml_vec_int32, index int) int32 {
    return vec_get__int32(self, index)
}

func _goml_Vec_i32_last(self *_goml_vec_int32) _goml_Option__i32 {
    var len_ int = vec_len__int32(self)
    if len_ == 0 {
        return _goml_Option__i32(0)
    } else {
        var t1 int = len_ - 1
        var t2 int32 = vec_get__int32(self, t1)
        return _goml_Option__i32(uint64(int64(t2) + 2147483648) + 1)
    }
}

func _goml_Vec_i32_pop(self *_goml_vec_int32) _goml_Option__i32 {
    var len_ int = vec_len__int32(self)
    if len_ == 0 {
        return _goml_Option__i32(0)
    } else {
        var t1 int = len_ - 1
        var value int32 = vec_get__int32(self, t1)
        var t2 int = len_ - 1
        vec_truncate__int32(self, t2)
        return _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
    }
}

func _goml_Vec_i32_truncate(self *_goml_vec_int32, len_ int) struct{} {
    vec_truncate__int32(self, len_)
    return struct{}{}
}

func _goml_Vec_i32_is_empty(self *_goml_vec_int32) bool {
    var t0 int = vec_len__int32(self)
    return t0 == 0
}

func _goml_Vec_i32_clear(self *_goml_vec_int32) struct{} {
    var len_ int = 0
    vec_truncate__int32(self, len_)
    return struct{}{}
}

func _goml_HashMap_string_i32_new() *_goml_map_string_int32 {
    return hashmap_new__string_int32()
}

func _goml_HashMap_string_i32_set(self *_goml_map_string_int32, key string, value int32) struct{} {
    hashmap_set__string_int32(self, key, value)
    return struct{}{}
}

func _goml_HashMap_string_i32_entries(self *_goml_map_string_int32) *_goml_vec_Tuple2_string_int32 {
    return hashmap_entries__string_int32(self)
}

func _goml_Vec_string_i32_len(self *_goml_vec_Tuple2_string_int32) int {
    return vec_len__Tuple2_string_int32(self)
}

func _goml_FnIterator_char_from_fn(next_fn func() _goml_Option__char) _goml_FnIterator__char {
    return _goml_FnIterator__char{
        next_fn: next_fn,
    }
}

func _goml_ToString_char_to_string(self rune) string {
    var t0 uint32 = uint32(rune(self))
    if utf8_valid_scalar(t0) {
        return _goml_runtime_core_char_to_string(self)
    } else {
        _goml_runtime_core_string_get("", -1)
        return ""
    }
}

func _goml_FnIterator_isize_char_from_fn(next_fn func() _goml_Option__tuple_isize_and_char) _goml_FnIterator__tuple_isize_and_char {
    return _goml_FnIterator__tuple_isize_and_char{
        next_fn: next_fn,
    }
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    if t0 < 0 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        return "-" + t4
    } else {
        var t6 uint64 = uint64(int64(t0))
        return decimal_string(t6)
    }
}

func char_to_string_1(value rune) string {
    var t0 uint32 = uint32(rune(value))
    var t1 bool
    if t0 <= 1114111 {
        var t5 bool = t0 >= 55296
        var t6 bool
        if t5 {
            t6 = t0 <= 57343
        } else {
            t6 = false
        }
        t1 = !t6
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_char_to_string(value)
    } else {
        _goml_runtime_core_string_get("", -1)
        return ""
    }
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
}

func string_is_char_boundary_1(value string, index int) bool {
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t9 int = _goml_runtime_core_string_len(value)
        t1 = index > t9
    }
    if t1 {
        return false
    }
    var t2 int = _goml_runtime_core_string_len(value)
    if index == t2 {
        return true
    } else {
        var t4 uint8 = _goml_runtime_core_string_byte_get(value, index)
        var t5 uint8 = t4 & 192
        return t5 != 128
    }
}

func string_decode_utf8_at(value string, index int) _goml_Tuple3_bool_char_int {
    var length int = string_byte_len(value)
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = index >= length
    }
    if t1 {
        return _goml_Tuple3_bool_char_int{
            _0: false,
            _1: 0,
            _2: 0,
        }
    }
    var t2 uint8 = string_byte_get(value, index)
    var first uint32 = uint32(uint8(t2))
    if first < 128 {
        var width int = 1
        var t4 _goml_Option__char = __goml_builtin_char_from_uint32(first)
        if t4 != _goml_Option__char(0) {
            var t6 rune = rune(uint64(t4) - 1)
            return _goml_Tuple3_bool_char_int{
                _0: true,
                _1: t6,
                _2: width,
            }
        } else {
            return utf8_invalid_decode()
        }
    } else {
        if first < 194 {
            return _goml_Tuple3_bool_char_int{
                _0: false,
                _1: 0,
                _2: 0,
            }
        }
        if first < 224 {
            var t11 int = length - index
            if t11 < 2 {
                return _goml_Tuple3_bool_char_int{
                    _0: false,
                    _1: 0,
                    _2: 0,
                }
            }
            var t13 int = index + 1
            var t14 uint8 = _goml_runtime_core_string_byte_get(value, t13)
            var second uint32 = uint32(uint8(t14))
            var t15 bool
            if second < 128 {
                t15 = true
            } else {
                t15 = second > 191
            }
            if t15 {
                return _goml_Tuple3_bool_char_int{
                    _0: false,
                    _1: 0,
                    _2: 0,
                }
            }
            var t17 uint32 = first & 31
            var t18 uint32 = t17 << 6
            var t19 uint32 = second & 63
            var t20 uint32 = t18 | t19
            var width_1 int = 2
            var t21 _goml_Option__char = __goml_builtin_char_from_uint32(t20)
            if t21 != _goml_Option__char(0) {
                var t23 rune = rune(uint64(t21) - 1)
                return _goml_Tuple3_bool_char_int{
                    _0: true,
                    _1: t23,
                    _2: width_1,
                }
            } else {
                return utf8_invalid_decode()
            }
        } else {
            if first < 240 {
                var t30 int = length - index
                if t30 < 3 {
                    return _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                }
                var t32 int = index + 1
                var t33 uint8 = string_byte_get(value, t32)
                var second_1 uint32 = uint32(uint8(t33))
                var t34 int = index + 2
                var t35 uint8 = string_byte_get(value, t34)
                var third uint32 = uint32(uint8(t35))
                var t36 bool = utf8_invalid_continuation(second_1)
                var t37 bool
                if t36 {
                    t37 = true
                } else {
                    if third < 128 {
                        t37 = true
                    } else {
                        t37 = third > 191
                    }
                }
                var t38 bool
                if t37 {
                    t38 = true
                } else {
                    if first == 224 {
                        t38 = second_1 < 160
                    } else {
                        t38 = false
                    }
                }
                var t39 bool
                if t38 {
                    t39 = true
                } else {
                    if first == 237 {
                        t39 = second_1 >= 160
                    } else {
                        t39 = false
                    }
                }
                if t39 {
                    return _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                }
                var t41 uint32 = first & 15
                var t42 uint32 = t41 << 12
                var t43 uint32 = second_1 & 63
                var t44 uint32 = t43 << 6
                var t45 uint32 = t42 | t44
                var t46 uint32 = third & 63
                var t47 uint32 = t45 | t46
                var width_2 int = 3
                var t48 _goml_Option__char = __goml_builtin_char_from_uint32(t47)
                if t48 != _goml_Option__char(0) {
                    var t50 rune = rune(uint64(t48) - 1)
                    return _goml_Tuple3_bool_char_int{
                        _0: true,
                        _1: t50,
                        _2: width_2,
                    }
                } else {
                    return utf8_invalid_decode()
                }
            } else {
                if first < 245 {
                    var t60 int = length - index
                    if t60 < 4 {
                        return utf8_invalid_decode()
                    }
                    var t62 int = index + 1
                    var t63 uint8 = string_byte_get(value, t62)
                    var second_2 uint32 = uint32(uint8(t63))
                    var t64 int = index + 2
                    var t65 uint8 = string_byte_get(value, t64)
                    var third_1 uint32 = uint32(uint8(t65))
                    var t66 int = index + 3
                    var t67 uint8 = string_byte_get(value, t66)
                    var fourth uint32 = uint32(uint8(t67))
                    var t68 bool = utf8_invalid_continuation(second_2)
                    var t69 bool
                    if t68 {
                        t69 = true
                    } else {
                        t69 = utf8_invalid_continuation(third_1)
                    }
                    var t70 bool
                    if t69 {
                        t70 = true
                    } else {
                        t70 = utf8_invalid_continuation(fourth)
                    }
                    var t71 bool
                    if t70 {
                        t71 = true
                    } else {
                        if first == 240 {
                            t71 = second_2 < 144
                        } else {
                            t71 = false
                        }
                    }
                    var t72 bool
                    if t71 {
                        t72 = true
                    } else {
                        if first == 244 {
                            t72 = second_2 > 143
                        } else {
                            t72 = false
                        }
                    }
                    if t72 {
                        return utf8_invalid_decode()
                    } else {
                        var t74 uint32 = first & 7
                        var t75 uint32 = t74 << 18
                        var t76 uint32 = second_2 & 63
                        var t77 uint32 = t76 << 12
                        var t78 uint32 = t75 | t77
                        var t79 uint32 = third_1 & 63
                        var t80 uint32 = t79 << 6
                        var t81 uint32 = t78 | t80
                        var t82 uint32 = fourth & 63
                        var t83 uint32 = t81 | t82
                        return utf8_valid_decode(t83, 4)
                    }
                } else {
                    return utf8_invalid_decode()
                }
            }
        }
    }
}

func __goml_builtin_string_concat(values *_goml_vec_string) string {
    var length int = 0
    var value_index int = 0
    Loop_loop0:
    for {
        var t15 int = vec_len__string(values)
        if value_index < t15 {
            var compound_old_2 int = length
            var t17 string = vec_get__string(values, value_index)
            var compound_value_2 int = _goml_runtime_core_string_len(t17)
            length = compound_old_2 + compound_value_2
            var compound_old_3 int = value_index
            var compound_value_3 int = 1
            value_index = compound_old_3 + compound_value_3
            continue
        } else {
            break Loop_loop0
        }
    }
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(length)
    value_index = 0
    Loop_loop1:
    for {
        var t2 int = vec_len__string(values)
        if value_index < t2 {
            var value string = vec_get__string(values, value_index)
            var byte_index int = 0
            Loop_loop2:
            for {
                var t6 int = _goml_runtime_core_string_len(value)
                if byte_index < t6 {
                    var t8 uint8 = _goml_runtime_core_string_byte_get(value, byte_index)
                    vec_push__uint8(bytes, t8)
                    var compound_old_1 int = byte_index
                    var compound_value_1 int = 1
                    byte_index = compound_old_1 + compound_value_1
                    continue
                } else {
                    break Loop_loop2
                }
            }
            var compound_old int = value_index
            var compound_value int = 1
            value_index = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    return t0._1
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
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

func utf8_valid_scalar(value uint32) bool {
    if value <= 1114111 {
        var t1 bool = value >= 55296
        var t2 bool
        if t1 {
            t2 = value <= 57343
        } else {
            t2 = false
        }
        return !t2
    } else {
        return false
    }
}

func string_byte_get(self string, index int) uint8 {
    return _goml_runtime_core_string_byte_get(self, index)
}

func utf8_invalid_decode() _goml_Tuple3_bool_char_int {
    return _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
}

func utf8_valid_decode(value uint32, width int) _goml_Tuple3_bool_char_int {
    var t1 rune
    var t3 bool = utf8_valid_scalar(value)
    Shared_commute_arm0:
    for {
        if t3 {
            var t4 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
            t1 = t4._1
        } else {
            break Shared_commute_arm0
        }
        return _goml_Tuple3_bool_char_int{
            _0: true,
            _1: t1,
            _2: width,
        }
    }
    return _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
}

func utf8_invalid_continuation(value uint32) bool {
    if value < 128 {
        return true
    } else {
        return value > 191
    }
}

func __goml_builtin_uint8_to_string(value uint8) string {
    var t0 uint64 = uint64(uint8(value))
    return decimal_string(t0)
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
    if t0 < 0 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        return "-" + t4
    } else {
        var t6 uint64 = uint64(int64(t0))
        return decimal_string(t6)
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

func __goml_builtin_char_from_uint32(value uint32) _goml_Option__char {
    var t0 bool
    if value <= 1114111 {
        var t5 bool = value >= 55296
        var t6 bool
        if t5 {
            t6 = value <= 57343
        } else {
            t6 = false
        }
        t0 = !t6
    } else {
        t0 = false
    }
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        return _goml_Option__char(uint64(uint32(t2)) + 1)
    } else {
        return _goml_Option__char(0)
    }
}

func closure_string_chars_0_apply(env closure_env_string_chars_0) _goml_Option__char {
    var self string = env.self
    var index *_goml_ref_int = env.index
    var t0 int = ref_get__int(index)
    var t1 _goml_Tuple2_char_int
    var t7 _goml_Tuple3_bool_char_int = string_decode_utf8_at(self, t0)
    var t8 bool = t7._0
    var t9 rune = t7._1
    var t10 int = t7._2
    if t8 {
        var t11 _goml_Tuple2_char_int = _goml_Tuple2_char_int{
            _0: t9,
            _1: t10,
        }
        t1 = t11
    } else {
        return _goml_Option__char(0)
    }
    var t2 rune = t1._0
    var t3 int = t1._1
    var compound_old int = ref_get__int(index)
    var t4 int = compound_old + t3
    ref_set__int(index, t4)
    return _goml_Option__char(uint64(uint32(t2)) + 1)
}

func closure_string_char_indices_0_apply(env closure_env_string_char_indices_0) _goml_Option__tuple_isize_and_char {
    var index *_goml_ref_int = env.index
    var self string = env.self
    var current int = ref_get__int(index)
    var t0 _goml_Tuple2_char_int
    var t6 _goml_Tuple3_bool_char_int = string_decode_utf8_at(self, current)
    var t7 bool = t6._0
    var t8 rune = t6._1
    var t9 int = t6._2
    if t7 {
        var t10 _goml_Tuple2_char_int = _goml_Tuple2_char_int{
            _0: t8,
            _1: t9,
        }
        t0 = t10
    } else {
        return _goml_Option__tuple_isize_and_char{
            _tag: 0,
        }
    }
    var t1 rune = t0._0
    var t2 int = t0._1
    var t3 int = current + t2
    ref_set__int(index, t3)
    var t4 _goml_Tuple2_int_char = _goml_Tuple2_int_char{
        _0: current,
        _1: t1,
    }
    return _goml_Option__tuple_isize_and_char{
        _p0: t4,
        _tag: 1,
    }
}

func main() {
    main0()
}
