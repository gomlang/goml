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

type _goml_Boxed struct {
    value int32
}

type _goml_Ordering uint8

func _goml_Display_i32_show(self int32) string {
    return __goml_builtin_int32_to_string(self)
}

func main_Debug_i32_show(self int32) string {
    var t0 string = __goml_builtin_int32_to_string(self)
    return "i32(" + t0 + ")"
}

func _goml_MyHash_i32_hash(self int32) int32 {
    var t0 int32 = self * 16777619
    return t0 + 216613626
}

func _goml_Add_i32_add(self int32, other int32) int32 {
    return self + other
}

func _goml_Inspect_i32_inspect(self int32) string {
    var t0 string = __goml_builtin_int32_to_string(self)
    return "<" + t0 + ">"
}

func _goml_Display_Boxed_show(self _goml_Boxed) string {
    var t0 int32 = self.value
    var t1 string = __goml_builtin_int32_to_string(t0)
    return "Boxed(" + t1 + ")"
}

func main_Debug_Boxed_show(self _goml_Boxed) string {
    var t0 int32 = self.value
    var t1 string = __goml_builtin_int32_to_string(t0)
    return "Boxed{value=" + t1 + "}"
}

func _goml_MyHash_Boxed_hash(self _goml_Boxed) int32 {
    var t0 int32 = self.value
    var t1 int32 = t0 * 31
    var t2 int32 = t1 + 7
    return t2 * 1315423911
}

func _goml_Add_Boxed_add(self _goml_Boxed, other _goml_Boxed) _goml_Boxed {
    var t0 int32 = self.value
    var t1 int32 = other.value
    var t2 int32 = t0 + t1
    return _goml_Boxed{
        value: t2,
    }
}

func _goml_Inspect_Boxed_inspect(self _goml_Boxed) string {
    var t0 int32 = self.value
    var t1 string = __goml_builtin_int32_to_string(t0)
    return "[" + t1 + "]"
}

func main0() struct{} {
    var tag int32 = 7
    var left int32 = 10
    var right int32 = 32
    var sum_tag int32 = 0
    var first int32 = 1
    var second int32 = 2
    var third int32 = 3
    var t0 string
    var combined_1 int32 = combine_scaled__T_i32(left, right, 2)
    t0 = report_pair__Q_i32__T_i32(tag, left, right, combined_1)
    var t35 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t35)
    var t2 _goml_Boxed = _goml_Boxed{
        value: 99,
    }
    var t3 _goml_Boxed = _goml_Boxed{
        value: 3,
    }
    var t4 _goml_Boxed = _goml_Boxed{
        value: 4,
    }
    var t5 string
    var combined _goml_Boxed = combine_scaled__T_Boxed(t3, t4, 2)
    t5 = report_pair__Q_Boxed__T_Boxed(t2, t3, t4, combined)
    var t32 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t32)
    var t7 string
    var t25 int32 = _goml_Add_i32_add(first, second)
    var total_1 int32 = _goml_Add_i32_add(t25, third)
    var header_1 string = tag_text__Q_i32(sum_tag)
    var h_1 int32 = _goml_MyHash_i32_hash(total_1)
    var t26 string = header_1 + " "
    var t27 string = _goml_Inspect_i32_inspect(total_1)
    var t28 string = t26 + t27
    var t29 string = i32_to_string(h_1)
    var t30 string = " @" + t29
    t7 = t28 + t30
    var t23 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t23)
    var t9 _goml_Boxed = _goml_Boxed{
        value: 1,
    }
    var t10 _goml_Boxed = _goml_Boxed{
        value: 5,
    }
    var t11 _goml_Boxed = _goml_Boxed{
        value: 6,
    }
    var t12 _goml_Boxed = _goml_Boxed{
        value: 7,
    }
    var t13 string
    var t16 _goml_Boxed = _goml_Add_Boxed_add(t10, t11)
    var total _goml_Boxed = _goml_Add_Boxed_add(t16, t12)
    var header string = tag_text__Q_Boxed(t9)
    var h int32 = _goml_MyHash_Boxed_hash(total)
    var t17 string = header + " "
    var t18 string = _goml_Inspect_Boxed_inspect(total)
    var t19 string = t17 + t18
    var t20 string = i32_to_string(h)
    var t21 string = " @" + t20
    t13 = t19 + t21
    var t14 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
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

func _goml_ToString_string_to_string(self string) string {
    return self
}

func combine_scaled__T_i32(a int32, b int32, factor int32) int32 {
    var t0 int32 = a + b
    return t0 * factor
}

func report_pair__Q_i32__T_i32(tag int32, a int32, b int32, combined int32) string {
    var same bool = a == b
    var header string
    var t15 string = main_Debug_i32_show(tag)
    var t16 string = t15 + "#"
    var t17 int32 = _goml_MyHash_i32_hash(tag)
    var t18 string = i32_to_string(t17)
    header = t16 + t18
    var repr string
    var t11 string = main_Debug_i32_show(combined)
    var t12 string = t11 + " / "
    var t13 string = _goml_Display_i32_show(combined)
    repr = t12 + t13
    var h int32
    var t9 int32 = combined * 16777619
    h = t9 + 216613626
    var t1 string = header + " " + repr
    var t2 string
    if same {
        t2 = "true"
    } else {
        t2 = "false"
    }
    var t3 string = " | eq=" + t2
    var t4 string = __goml_builtin_int32_to_string(h)
    var t5 string = " | hash=" + t4
    var t6 string = t3 + t5
    return t1 + t6
}

func combine_scaled__T_Boxed(a _goml_Boxed, b _goml_Boxed, factor int32) _goml_Boxed {
    var t4 int32 = a.value
    var t5 int32 = b.value
    var t6 int32 = t4 + t5
    var t7 _goml_Boxed = _goml_Boxed{
        value: t6,
    }
    var t1 int32 = t7.value
    var t2 int32 = t1 * factor
    return _goml_Boxed{
        value: t2,
    }
}

func report_pair__Q_Boxed__T_Boxed(tag _goml_Boxed, a _goml_Boxed, b _goml_Boxed, combined _goml_Boxed) string {
    var same bool
    var t22 int32 = a.value
    var t23 int32 = b.value
    same = t22 == t23
    var header string
    var t17 string = main_Debug_Boxed_show(tag)
    var t18 string = t17 + "#"
    var t19 int32 = _goml_MyHash_Boxed_hash(tag)
    var t20 string = i32_to_string(t19)
    header = t18 + t20
    var repr string
    var t13 string = main_Debug_Boxed_show(combined)
    var t14 string = t13 + " / "
    var t15 string = _goml_Display_Boxed_show(combined)
    repr = t14 + t15
    var h int32
    var t9 int32 = combined.value
    var t10 int32 = t9 * 31
    var t11 int32 = t10 + 7
    h = t11 * 1315423911
    var t1 string = header + " " + repr
    var t2 string
    if same {
        t2 = "true"
    } else {
        t2 = "false"
    }
    var t3 string = " | eq=" + t2
    var t4 string = __goml_builtin_int32_to_string(h)
    var t5 string = " | hash=" + t4
    var t6 string = t3 + t5
    return t1 + t6
}

func tag_text__Q_i32(tag int32) string {
    var t0 string
    var t8 string = i32_to_string(tag)
    t0 = "i32(" + t8 + ")"
    var t1 string = t0 + "#"
    var t2 int32
    var t6 int32 = tag * 16777619
    t2 = t6 + 216613626
    var t3 string = __goml_builtin_int32_to_string(t2)
    return t1 + t3
}

func tag_text__Q_Boxed(tag _goml_Boxed) string {
    var t0 string
    var t10 int32 = tag.value
    var t11 string = i32_to_string(t10)
    t0 = "Boxed{value=" + t11 + "}"
    var t1 string = t0 + "#"
    var t2 int32
    var t6 int32 = tag.value
    var t7 int32 = t6 * 31
    var t8 int32 = t7 + 7
    t2 = t8 * 1315423911
    var t3 string = __goml_builtin_int32_to_string(t2)
    return t1 + t3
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
