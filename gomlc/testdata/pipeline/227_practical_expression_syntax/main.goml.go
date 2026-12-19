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

func vec_set__int(vec *_goml_vec_int, index int, value int) struct{} {
    vec.items[index] = value
    return struct{}{}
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

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
}

type _goml_Tuple2_string_int struct {
    _0 string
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

type _goml_Point struct {
    x int
    y int
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func record(log *_goml_ref_string, label string, value int) int {
    var t0 string
    var t3 string = ref_get__string(log)
    t0 = t3
    var t1 string = t0 + label
    ref_set__string(log, t1)
    return value
}

func record_point(log *_goml_ref_string, label string, value _goml_Point) _goml_Point {
    var t0 string
    var t3 string = ref_get__string(log)
    t0 = t3
    var t1 string = t0 + label
    ref_set__string(log, t1)
    return value
}

func record_vec(log *_goml_ref_string, label string, value *_goml_vec_int) *_goml_vec_int {
    var t0 string
    var t3 string = ref_get__string(log)
    t0 = t3
    var t1 string = t0 + label
    ref_set__string(log, t1)
    return value
}

func main0() struct{} {
    var number int = 5
    var compound_old int = number
    var compound_value int = 3
    var t0 int = compound_old + compound_value
    number = t0
    var compound_old_1 int = number
    var compound_value_1 int = 2
    var t2 int = compound_old_1 * compound_value_1
    number = t2
    var compound_old_2 int = number
    var compound_value_2 int = 1
    var t4 int = compound_old_2 >> compound_value_2
    number = t4
    var t6 string = isize_to_string(number)
    println__T_string(t6)
    var direct _goml_Point = _goml_Point{
        x: 3,
        y: 4,
    }
    var compound_old_3 int = direct.x
    var value_5 int = 5
    var place_parent _goml_Point = direct
    var t7 int = compound_old_3 + value_5
    var t8 int = place_parent.y
    var t9 _goml_Point = _goml_Point{
        x: t7,
        y: t8,
    }
    direct = t9
    var t11 int = direct.x
    var t12 string = _goml_ToString_isize_to_string(t11)
    var t13 string = "" + t12
    var t14 string = t13 + ","
    var t15 int = direct.y
    var t16 string = _goml_ToString_isize_to_string(t15)
    var t17 string = t14 + t16
    println__T_string(t17)
    var pair _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 2,
        _1: 9,
    }
    var compound_old_4 int = pair._0
    var value_6 int = 3
    var place_parent_1 _goml_Tuple2_int_int = pair
    var t18 int = compound_old_4 * value_6
    var t19 int = place_parent_1._1
    var t20 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: t18,
        _1: t19,
    }
    pair = t20
    var t22 int = pair._0
    var t23 string = _goml_ToString_isize_to_string(t22)
    var t24 string = "" + t23
    var t25 string = t24 + ","
    var t26 int = pair._1
    var t27 string = _goml_ToString_isize_to_string(t26)
    var t28 string = t25 + t27
    println__T_string(t28)
    var log *_goml_ref_string = _goml_Ref_string_new("")
    var base _goml_Point = _goml_Point{
        x: 1,
        y: 2,
    }
    var struct_update_field int = record(log, "F", 7)
    var struct_update_base _goml_Point = record_point(log, "B", base)
    var t29 int = struct_update_base.y
    var t30 string = _goml_Ref_string_get(log)
    println__T_string(t30)
    var t31 string = _goml_ToString_isize_to_string(struct_update_field)
    var t32 string = "" + t31
    var t33 string = t32 + ","
    var t34 string = _goml_ToString_isize_to_string(t29)
    var t35 string = t33 + t34
    println__T_string(t35)
    _goml_Ref_string_set(log, "")
    var t36 int = record(log, "A", 10)
    var t37 int = record(log, "B", 20)
    var t38 [2]int = [2]int{t36, t37}
    var values *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t38)
    var place_root *_goml_vec_int = record_vec(log, "R", values)
    var index int = record(log, "I", 1)
    var place int = vec_get__int(place_root, index)
    var value_7 int = record(log, "V", 5)
    var t39 int = place + value_7
    vec_set__int(place_root, index, t39)
    var t41 string = _goml_Ref_string_get(log)
    println__T_string(t41)
    var t42 int = _goml_Vec_isize_get(values, 0)
    var t43 string = _goml_ToString_isize_to_string(t42)
    var t44 string = "" + t43
    var t45 string = t44 + ","
    var t46 int = _goml_Vec_isize_get(values, 1)
    var t47 string = _goml_ToString_isize_to_string(t46)
    var t48 string = t45 + t47
    var t99 string = _goml_ToString_string_to_string(t48)
    _goml_runtime_core_string_println(t99)
    var value_4 string = ""
    ref_set__string(log, value_4)
    var t49 string = "" + "k"
    var t50 int
    var label_3 string = "K"
    var value_3 int = 1
    var t95 string = _goml_Ref_string_get(log)
    var t96 string = t95 + label_3
    _goml_Ref_string_set(log, t96)
    t50 = value_3
    var t51 string
    var t94 string = __goml_builtin_int_to_string(t50)
    t51 = t94
    var t52 string = t49 + t51
    var t53 int
    var label_2 string = "V"
    var value_2 int = 11
    var t91 string = _goml_Ref_string_get(log)
    var t92 string = t91 + label_2
    _goml_Ref_string_set(log, t92)
    t53 = value_2
    var t54 _goml_Tuple2_string_int = _goml_Tuple2_string_int{
        _0: t52,
        _1: t53,
    }
    var t55 int
    var label_1 string = "A"
    var value_1 int = 1
    var t88 string = _goml_Ref_string_get(log)
    var t89 string = t88 + label_1
    _goml_Ref_string_set(log, t89)
    t55 = value_1
    var t56 _goml_Tuple2_string_int = _goml_Tuple2_string_int{
        _0: "same",
        _1: t55,
    }
    var t57 int
    var label string = "B"
    var value int = 2
    var t85 string = _goml_Ref_string_get(log)
    var t86 string = t85 + label
    _goml_Ref_string_set(log, t86)
    t57 = value
    var t58 _goml_Tuple2_string_int = _goml_Tuple2_string_int{
        _0: "same",
        _1: t57,
    }
    var table *_goml_map_string_int = &_goml_map_string_int{
        indices: make(map[string]int, 3),
        entries: make([]_goml_entry_string_int, 0, 3),
        len: 0,
    }
    hashmap_set__string_int(table, t54._0, t54._1)
    hashmap_set__string_int(table, t56._0, t56._1)
    hashmap_set__string_int(table, t58._0, t58._1)
    var t60 string
    var t84 string = ref_get__string(log)
    t60 = t84
    var t82 string = _goml_ToString_string_to_string(t60)
    _goml_runtime_core_string_println(t82)
    var t61 _goml_Option__isize
    var key string = "same"
    var t81 _goml_Option__isize = hashmap_get__string_int(table, key)
    t61 = t81
    var t62 string
    switch t61._tag {
    case 0:
        t62 = "missing"
    case 1:
        var t79 int = t61._p0
        var t80 string = __goml_builtin_int_to_string(t79)
        t62 = t80
    default:
        panic("non-exhaustive match")
    }
    var t77 string = _goml_ToString_string_to_string(t62)
    _goml_runtime_core_string_println(t77)
    var empty_values *_goml_vec_int
    var t76 *_goml_vec_int = vec_new__int()
    empty_values = t76
    var empty_table *_goml_map_string_int
    var t75 *_goml_map_string_int = hashmap_new__string_int()
    empty_table = t75
    var t63 string = "" + "empty="
    var t64 int
    var t74 int = vec_len__int(empty_values)
    t64 = t74
    var t65 int
    var t73 int = hashmap_len__string_int(empty_table)
    t65 = t73
    var t66 int = t64 + t65
    var t67 string
    var t72 string = __goml_builtin_int_to_string(t66)
    t67 = t72
    var t68 string = t63 + t67
    var t69 string = t68 + " {ok}"
    var t70 string = _goml_ToString_string_to_string(t69)
    _goml_runtime_core_string_println(t70)
    return struct{}{}
}

func _goml_Ref_string_get(self *_goml_ref_string) string {
    var t0 string = ref_get__string(self)
    return t0
}

func _goml_Ref_string_set(self *_goml_ref_string, value string) struct{} {
    ref_set__string(self, value)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_Ref_string_new(value string) *_goml_ref_string {
    var t0 *_goml_ref_string = ref__string(value)
    return t0
}

func _goml_Vec_isize_get(self *_goml_vec_int, index int) int {
    var t0 int = vec_get__int(self, index)
    return t0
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
