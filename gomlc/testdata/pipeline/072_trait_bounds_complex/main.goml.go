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
    var t0 string = __goml_builtin_int32_to_string(self)
    return t0
}

func main_Debug_i32_show(self int32) string {
    var t0 string
    var t3 string = __goml_builtin_int32_to_string(self)
    t0 = t3
    var t1 string = "i32(" + t0
    var t2 string = t1 + ")"
    return t2
}

func _goml_MyHash_i32_hash(self int32) int32 {
    var t0 int32 = self * 16777619
    var t1 int32 = t0 + 216613626
    return t1
}

func _goml_Add_i32_add(self int32, other int32) int32 {
    var t0 int32 = self + other
    return t0
}

func _goml_Inspect_i32_inspect(self int32) string {
    var t0 string
    var t3 string = __goml_builtin_int32_to_string(self)
    t0 = t3
    var t1 string = "<" + t0
    var t2 string = t1 + ">"
    return t2
}

func _goml_Display_Boxed_show(self _goml_Boxed) string {
    var t0 int32 = self.value
    var t1 string
    var t4 string = __goml_builtin_int32_to_string(t0)
    t1 = t4
    var t2 string = "Boxed(" + t1
    var t3 string = t2 + ")"
    return t3
}

func main_Debug_Boxed_show(self _goml_Boxed) string {
    var t0 int32 = self.value
    var t1 string
    var t4 string = __goml_builtin_int32_to_string(t0)
    t1 = t4
    var t2 string = "Boxed{value=" + t1
    var t3 string = t2 + "}"
    return t3
}

func _goml_MyHash_Boxed_hash(self _goml_Boxed) int32 {
    var t0 int32 = self.value
    var t1 int32 = t0 * 31
    var t2 int32 = t1 + 7
    var t3 int32 = t2 * 1315423911
    return t3
}

func _goml_Add_Boxed_add(self _goml_Boxed, other _goml_Boxed) _goml_Boxed {
    var t0 int32 = self.value
    var t1 int32 = other.value
    var t2 int32 = t0 + t1
    var t3 _goml_Boxed = _goml_Boxed{
        value: t2,
    }
    return t3
}

func _goml_Inspect_Boxed_inspect(self _goml_Boxed) string {
    var t0 int32 = self.value
    var t1 string
    var t4 string = __goml_builtin_int32_to_string(t0)
    t1 = t4
    var t2 string = "[" + t1
    var t3 string = t2 + "]"
    return t3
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
    var t37 string = report_pair__Q_i32__T_i32(tag, left, right, combined_1)
    t0 = t37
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
    var t34 string = report_pair__Q_Boxed__T_Boxed(t2, t3, t4, combined)
    t5 = t34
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
    var t31 string = t28 + t30
    t7 = t31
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
    var t22 string = t19 + t21
    t13 = t22
    var t14 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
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

func _goml_ToString_string_to_string(self string) string {
    return self
}

func combine_scaled__T_i32(a int32, b int32, factor int32) int32 {
    var t0 int32
    var t2 int32 = a + b
    t0 = t2
    var t1 int32 = t0 * factor
    return t1
}

func report_pair__Q_i32__T_i32(tag int32, a int32, b int32, combined int32) string {
    var same bool
    var t20 bool = a == b
    same = t20
    var header string
    var t15 string = main_Debug_i32_show(tag)
    var t16 string = t15 + "#"
    var t17 int32 = _goml_MyHash_i32_hash(tag)
    var t18 string = i32_to_string(t17)
    var t19 string = t16 + t18
    header = t19
    var repr string
    var t11 string = main_Debug_i32_show(combined)
    var t12 string = t11 + " / "
    var t13 string = _goml_Display_i32_show(combined)
    var t14 string = t12 + t13
    repr = t14
    var h int32
    var t9 int32 = combined * 16777619
    var t10 int32 = t9 + 216613626
    h = t10
    var t0 string = header + " "
    var t1 string = t0 + repr
    var t2 string
    if same {
        t2 = "true"
    } else {
        t2 = "false"
    }
    var t3 string = " | eq=" + t2
    var t4 string
    var t8 string = __goml_builtin_int32_to_string(h)
    t4 = t8
    var t5 string = " | hash=" + t4
    var t6 string = t3 + t5
    var t7 string = t1 + t6
    return t7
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
    var t3 _goml_Boxed = _goml_Boxed{
        value: t2,
    }
    return t3
}

func report_pair__Q_Boxed__T_Boxed(tag _goml_Boxed, a _goml_Boxed, b _goml_Boxed, combined _goml_Boxed) string {
    var same bool
    var t22 int32 = a.value
    var t23 int32 = b.value
    var t24 bool = t22 == t23
    same = t24
    var header string
    var t17 string = main_Debug_Boxed_show(tag)
    var t18 string = t17 + "#"
    var t19 int32 = _goml_MyHash_Boxed_hash(tag)
    var t20 string = i32_to_string(t19)
    var t21 string = t18 + t20
    header = t21
    var repr string
    var t13 string = main_Debug_Boxed_show(combined)
    var t14 string = t13 + " / "
    var t15 string = _goml_Display_Boxed_show(combined)
    var t16 string = t14 + t15
    repr = t16
    var h int32
    var t9 int32 = combined.value
    var t10 int32 = t9 * 31
    var t11 int32 = t10 + 7
    var t12 int32 = t11 * 1315423911
    h = t12
    var t0 string = header + " "
    var t1 string = t0 + repr
    var t2 string
    if same {
        t2 = "true"
    } else {
        t2 = "false"
    }
    var t3 string = " | eq=" + t2
    var t4 string
    var t8 string = __goml_builtin_int32_to_string(h)
    t4 = t8
    var t5 string = " | hash=" + t4
    var t6 string = t3 + t5
    var t7 string = t1 + t6
    return t7
}

func tag_text__Q_i32(tag int32) string {
    var t0 string
    var t8 string = i32_to_string(tag)
    var t9 string = "i32(" + t8
    var t10 string = t9 + ")"
    t0 = t10
    var t1 string = t0 + "#"
    var t2 int32
    var t6 int32 = tag * 16777619
    var t7 int32 = t6 + 216613626
    t2 = t7
    var t3 string
    var t5 string = __goml_builtin_int32_to_string(t2)
    t3 = t5
    var t4 string = t1 + t3
    return t4
}

func tag_text__Q_Boxed(tag _goml_Boxed) string {
    var t0 string
    var t10 int32 = tag.value
    var t11 string = i32_to_string(t10)
    var t12 string = "Boxed{value=" + t11
    var t13 string = t12 + "}"
    t0 = t13
    var t1 string = t0 + "#"
    var t2 int32
    var t6 int32 = tag.value
    var t7 int32 = t6 * 31
    var t8 int32 = t7 + 7
    var t9 int32 = t8 * 1315423911
    t2 = t9
    var t3 string
    var t5 string = __goml_builtin_int32_to_string(t2)
    t3 = t5
    var t4 string = t1 + t3
    return t4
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
