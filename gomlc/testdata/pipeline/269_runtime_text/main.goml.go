package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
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

type _goml_vec_string struct {
    items []string
}

func vec_get__string(vec *_goml_vec_string, index int) string {
    return vec.items[index]
}

func vec_len__string(vec *_goml_vec_string) int {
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

type _goml_Ordering uint8

func main0() struct{} {
    var minimum_lhs int64 = -9223372036854775807
    var minimum_rhs int64 = 1
    var minimum int64 = minimum_lhs - minimum_rhs
    var maximum int64 = 9223372036854775807
    var unsigned uint64 = 18446744073709551615
    var t10 string = _goml_ToString_i64_to_string(minimum)
    _goml_runtime_core_string_println(t10)
    var t8 string = _goml_ToString_i64_to_string(maximum)
    _goml_runtime_core_string_println(t8)
    var t6 string = _goml_ToString_u64_to_string(unsigned)
    _goml_runtime_core_string_println(t6)
    var t0 [3]string = [3]string{"go", "ml", "!"}
    var t1 *_goml_vec_string = func(values [3]string) *_goml_vec_string {
        var storage struct {
            vector _goml_vec_string
            values [3]string
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t0)
    var t2 string
    var t5 string = __goml_builtin_string_concat(t1)
    t2 = t5
    var t3 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t3)
    return struct{}{}
}

func _goml_ToString_i64_to_string(self int64) string {
    var t0 string = signed_decimal_string(self)
    return t0
}

func _goml_ToString_u64_to_string(self uint64) string {
    var t0 string = decimal_string(self)
    return t0
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_string_concat(values *_goml_vec_string) string {
    var length int = 0
    var value_index int = 0
    Loop_loop0:
    for {
        var t15 int
        var t23 int = vec_len__string(values)
        t15 = t23
        var t16 bool = value_index < t15
        if t16 {
            var compound_old_2 int = length
            var t17 string = vec_get__string(values, value_index)
            var compound_value_2 int
            var t22 int = _goml_runtime_core_string_len(t17)
            compound_value_2 = t22
            var t18 int = compound_old_2 + compound_value_2
            length = t18
            var compound_old_3 int = value_index
            var compound_value_3 int = 1
            var t20 int = compound_old_3 + compound_value_3
            value_index = t20
            continue
        } else {
            break Loop_loop0
        }
    }
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(length)
    value_index = 0
    Loop_loop1:
    for {
        var t2 int
        var t14 int = vec_len__string(values)
        t2 = t14
        var t3 bool = value_index < t2
        if t3 {
            var value string = vec_get__string(values, value_index)
            var byte_index int = 0
            Loop_loop2:
            for {
                var t6 int
                var t13 int = _goml_runtime_core_string_len(value)
                t6 = t13
                var t7 bool = byte_index < t6
                if t7 {
                    var t8 uint8
                    var t12 uint8 = _goml_runtime_core_string_byte_get(value, byte_index)
                    t8 = t12
                    vec_push__uint8(bytes, t8)
                    var compound_old_1 int = byte_index
                    var compound_value_1 int = 1
                    var t9 int = compound_old_1 + compound_value_1
                    byte_index = t9
                    continue
                } else {
                    break Loop_loop2
                }
            }
            var compound_old int = value_index
            var compound_value int = 1
            var t4 int = compound_old + compound_value
            value_index = t4
            continue
        } else {
            break Loop_loop1
        }
    }
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t1 string = t0._1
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
