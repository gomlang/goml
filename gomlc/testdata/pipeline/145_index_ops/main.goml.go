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

func array_get__2_int(arr [2]int, index int) int {
    return arr[index]
}

func array_get__3_int(arr [3]int, index int) int {
    return arr[index]
}

func array_get__2_int32(arr [2]int32, index int) int32 {
    return arr[index]
}

func array_get__2_Array2_int32(arr [2][2]int32, index int) [2]int32 {
    return arr[index]
}

type _goml_vec_int struct {
    items []int
}

func vec_new__int() *_goml_vec_int {
    return &_goml_vec_int{
        items: nil,
    }
}

func vec_with_capacity__int(capacity int) *_goml_vec_int {
    return &_goml_vec_int{
        items: make([]int, 0, capacity),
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

type _goml_vec_int32 struct {
    items []int32
}

func vec_new__int32() *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: nil,
    }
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

type _goml_vec_Array2_int32 struct {
    items [][2]int32
}

func vec_new__Array2_int32() *_goml_vec_Array2_int32 {
    return &_goml_vec_Array2_int32{
        items: nil,
    }
}

func vec_with_capacity__Array2_int32(capacity int) *_goml_vec_Array2_int32 {
    return &_goml_vec_Array2_int32{
        items: make([][2]int32, 0, capacity),
    }
}

func vec_push__Array2_int32(vec *_goml_vec_Array2_int32, elem [2]int32) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Array2_int32(vec *_goml_vec_Array2_int32, index int) [2]int32 {
    return vec.items[index]
}

func vec_set__Array2_int32(vec *_goml_vec_Array2_int32, index int, value [2]int32) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__Array2_int32(vec *_goml_vec_Array2_int32) int {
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

type _goml_ref_Array2_int32 struct {
    value [2]int32
}

func ref__Array2_int32(value [2]int32) *_goml_ref_Array2_int32 {
    return &_goml_ref_Array2_int32{
        value: value,
    }
}

func ref_get__Array2_int32(reference *_goml_ref_Array2_int32) [2]int32 {
    return reference.value
}

func ref_set__Array2_int32(reference *_goml_ref_Array2_int32, value [2]int32) struct{} {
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

type _goml_Tuple2_10Array2_int_int struct {
    _0 [2]int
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

type _goml_Holder struct {
    data [2]int32
    vecs *_goml_vec_Array2_int32
}

type _goml_Ordering uint8

type _goml_Option__i32 uint64

func main0() struct{} {
    var t0 [2]int = [2]int{31, 32}
    var t1 int = array_get__2_int(t0, 1)
    println__T_isize(t1)
    var arr [3]int = [3]int{1, 2, 3}
    var t2 int = array_get__3_int(arr, 0)
    println__T_isize(t2)
    var arr2 [3]int = [3]int{4, 5, 6}
    var index int = 1
    _ = arr2[index]
    var value int = 50
    arr2[index] = value
    var t5 int = array_get__3_int(arr2, 1)
    println__T_isize(t5)
    var t6 *_goml_vec_int = _goml_Vec_isize_new()
    var t7 *_goml_vec_int = _goml_Vec_isize_pushed(t6, 7)
    var t8 *_goml_vec_int = _goml_Vec_isize_pushed(t7, 8)
    var vec *_goml_vec_int = _goml_Vec_isize_pushed(t8, 9)
    var t9 int = vec_get__int(vec, 2)
    println__T_isize(t9)
    var t10 *_goml_vec_int32 = vec_new__int32()
    var t11 *_goml_vec_int32 = _goml_Vec_i32_pushed(t10, 10)
    var t12 *_goml_vec_int32 = _goml_Vec_i32_pushed(t11, 11)
    var vec2 *_goml_vec_int32 = _goml_Vec_i32_pushed(t12, 12)
    var index_1 int = 0
    vec_get__int32(vec2, index_1)
    var value_1 int32 = 100
    vec_set__int32(vec2, index_1, value_1)
    var t14 int32 = vec_get__int32(vec2, 0)
    var t83 string = _goml_ToString_i32_to_string(t14)
    _goml_runtime_core_string_println(t83)
    var s []int32
    var start int = 0
    var end int = 2
    s = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
        var view []int32 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(vec2, start, end)
    var t15 int32 = s[1]
    var t80 string = _goml_ToString_i32_to_string(t15)
    _goml_runtime_core_string_println(t80)
    var map_ *_goml_map_string_int32 = hashmap_new__string_int32()
    var index_2 string = "a"
    hashmap_get__string_int32(map_, index_2)
    var value_2 int32 = 13
    hashmap_set__string_int32(map_, index_2, value_2)
    var t17 _goml_Option__i32 = hashmap_get__string_int32(map_, "a")
    if t17 != _goml_Option__i32(0) {
        var t77 int32 = int32(int64(uint64(t17) - 1) - 2147483648)
        println__T_i32(t77)
    } else {
        println__T_string("none")
    }
    var t18 _goml_Option__i32 = hashmap_get__string_int32(map_, "missing")
    if t18 != _goml_Option__i32(0) {
        var t74 int32 = int32(int64(uint64(t18) - 1) - 2147483648)
        println__T_i32(t74)
    } else {
        println__T_string("none")
    }
    var t19 [2]int32 = [2]int32{1, 2}
    var t20 [2]int32 = [2]int32{3, 4}
    var matrix [2][2]int32 = [2][2]int32{t19, t20}
    var index_3 int = 1
    _ = matrix[index_3]
    var index_4 int = 0
    var t21 [2]int32 = matrix[index_3]
    _ = t21[index_4]
    var value_3 int32 = 30
    var place_parent_1 [2][2]int32 = matrix
    var place_parent_2 [2]int32 = place_parent_1[index_3]
    var t22 [2]int32 = place_parent_2
    t22[index_4] = value_3
    var t23 [2][2]int32 = place_parent_1
    t23[index_3] = t22
    matrix = t23
    var t25 [2]int32 = array_get__2_Array2_int32(matrix, 1)
    var t26 int32 = array_get__2_int32(t25, 0)
    var t71 string = _goml_ToString_i32_to_string(t26)
    _goml_runtime_core_string_println(t71)
    var t27 [2]int = [2]int{14, 15}
    var pair _goml_Tuple2_10Array2_int_int = _goml_Tuple2_10Array2_int_int{
        _0: t27,
        _1: 0,
    }
    var index_5 int = 1
    _ = pair._0[index_5]
    var value_4 int = 150
    var place_parent_3 _goml_Tuple2_10Array2_int_int = pair
    var place_parent_4 [2]int = place_parent_3._0
    var t29 [2]int = place_parent_4
    t29[index_5] = value_4
    var t30 int = place_parent_3._1
    var t31 _goml_Tuple2_10Array2_int_int = _goml_Tuple2_10Array2_int_int{
        _0: t29,
        _1: t30,
    }
    pair = t31
    var t33 [2]int = pair._0
    var t34 int = array_get__2_int(t33, 1)
    var t69 string = _goml_ToString_isize_to_string(t34)
    _goml_runtime_core_string_println(t69)
    var t35 [2]int32 = [2]int32{16, 17}
    var t36 *_goml_vec_Array2_int32 = vec_new__Array2_int32()
    var t37 [2]int32 = [2]int32{18, 19}
    var t38 *_goml_vec_Array2_int32 = _goml_Vec_i32_2_pushed(t36, t37)
    var t39 [2]int32 = [2]int32{20, 21}
    var t40 *_goml_vec_Array2_int32 = _goml_Vec_i32_2_pushed(t38, t39)
    var holder _goml_Holder = _goml_Holder{
        data: t35,
        vecs: t40,
    }
    var index_6 int = 0
    _ = holder.data[index_6]
    var value_5 int32 = 160
    var place_parent_5 _goml_Holder = holder
    var t42 [2]int32 = place_parent_5.data
    t42[index_6] = value_5
    var t43 *_goml_vec_Array2_int32 = place_parent_5.vecs
    var t44 _goml_Holder = _goml_Holder{
        data: t42,
        vecs: t43,
    }
    holder = t44
    var t46 [2]int32 = holder.data
    var t47 int32 = array_get__2_int32(t46, 0)
    var t66 string = _goml_ToString_i32_to_string(t47)
    _goml_runtime_core_string_println(t66)
    var place_container *_goml_vec_Array2_int32 = holder.vecs
    var index_7 int = 1
    vec_get__Array2_int32(place_container, index_7)
    var index_8 int = 0
    var t48 [2]int32 = vec_get__Array2_int32(place_container, index_7)
    _ = t48[index_8]
    var value_6 int32 = 200
    var place_parent_7 [2]int32 = vec_get__Array2_int32(place_container, index_7)
    var t49 [2]int32 = place_parent_7
    t49[index_8] = value_6
    vec_set__Array2_int32(place_container, index_7, t49)
    var t51 *_goml_vec_Array2_int32 = holder.vecs
    var t52 [2]int32 = vec_get__Array2_int32(t51, 1)
    var t53 int32 = array_get__2_int32(t52, 0)
    var t64 string = _goml_ToString_i32_to_string(t53)
    _goml_runtime_core_string_println(t64)
    var t54 [2]int32 = [2]int32{22, 23}
    var r *_goml_ref_Array2_int32 = ref__Array2_int32(t54)
    var index_9 int = 1
    _ = r.value[index_9]
    var value_7 int32 = 230
    var place_parent_8 [2]int32 = ref_get__Array2_int32(r)
    var t56 [2]int32 = place_parent_8
    t56[index_9] = value_7
    ref_set__Array2_int32(r, t56)
    var t58 [2]int32 = ref_get__Array2_int32(r)
    var t59 int32 = array_get__2_int32(t58, 1)
    var t60 string = _goml_ToString_i32_to_string(t59)
    _goml_runtime_core_string_println(t60)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_i32(value int32) struct{} {
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string = __goml_builtin_int_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_isize_new() *_goml_vec_int {
    return vec_new__int()
}

func _goml_Vec_isize_pushed(self *_goml_vec_int, elem int) *_goml_vec_int {
    var t0 int = vec_len__int(self)
    var t1 int = t0 + 1
    var result *_goml_vec_int = vec_with_capacity__int(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__int(self)
        if index < t3 {
            var t5 int = vec_get__int(self, index)
            vec_push__int(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__int(result, elem)
    return result
}

func _goml_Vec_i32_pushed(self *_goml_vec_int32, elem int32) *_goml_vec_int32 {
    var t0 int = vec_len__int32(self)
    var t1 int = t0 + 1
    var result *_goml_vec_int32 = vec_with_capacity__int32(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__int32(self)
        if index < t3 {
            var t5 int32 = vec_get__int32(self, index)
            vec_push__int32(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__int32(result, elem)
    return result
}

func _goml_Vec_i32_2_pushed(self *_goml_vec_Array2_int32, elem [2]int32) *_goml_vec_Array2_int32 {
    var t0 int = vec_len__Array2_int32(self)
    var t1 int = t0 + 1
    var result *_goml_vec_Array2_int32 = vec_with_capacity__Array2_int32(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__Array2_int32(self)
        if index < t3 {
            var t5 [2]int32 = vec_get__Array2_int32(self, index)
            vec_push__Array2_int32(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__Array2_int32(result, elem)
    return result
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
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
