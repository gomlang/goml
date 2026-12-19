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

type _goml_ref_Wide struct {
    value _goml_Wide
}

func ref__Wide(value _goml_Wide) *_goml_ref_Wide {
    return &_goml_ref_Wide{
        value: value,
    }
}

func ref_get__Wide(reference *_goml_ref_Wide) _goml_Wide {
    return reference.value
}

func ref_set__Wide(reference *_goml_ref_Wide, value _goml_Wide) struct{} {
    reference.value = value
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

type _goml_Wide struct {
    a int
    b int
    c int
    d int
    e int
    f int
    g int
    h int
    i int
    j int
}

type closure_env_make_reader_0 struct {
    value _goml_Wide
}

type closure_env_action_0 struct {
    value *_goml_ref_Wide
}

type _goml_Ordering uint8

func read(value *_goml_Wide, action func() struct{}, depth int) int {
    var t0 bool = depth == 0
    if t0 {
        action()
        var t1 int = (*value).a
        return t1
    } else {
        var t2 int = depth - 1
        var t3 int = read(value, action, t2)
        return t3
    }
}

func modify(value_pointer *_goml_Wide, depth int) _goml_Wide {
    var value _goml_Wide = *value_pointer
    var value_1 int = 7
    value.a = value_1
    var t11 bool = depth == 0
    if t11 {
        return value
    } else {
        var t12 int = depth - 1
        var t13 _goml_Wide = modify(&value, t12)
        return t13
    }
}

func make_reader(value *_goml_Wide, depth int) func() int {
    var t0 bool = depth == 0
    if t0 {
        var t1 closure_env_make_reader_0 = closure_env_make_reader_0{
            value: *value,
        }
        var t2 func() int = func() int {
            return closure_make_reader_0_apply(t1)
        }
        return t2
    } else {
        var t3 int = depth - 1
        var t4 func() int = make_reader(value, t3)
        return t4
    }
}

func main0() struct{} {
    var t0 _goml_Wide = _goml_Wide{
        a: 1,
        b: 2,
        c: 3,
        d: 4,
        e: 5,
        f: 6,
        g: 7,
        h: 8,
        i: 9,
        j: 10,
    }
    var value *_goml_ref_Wide = ref__Wide(t0)
    var t1 closure_env_action_0 = closure_env_action_0{
        value: value,
    }
    var action func() struct{} = func() struct{} {
        return closure_action_0_apply(t1)
    }
    var t2 _goml_Wide = ref_get__Wide(value)
    var t3 int = read(&t2, action, 2)
    var t38 string = _goml_ToString_isize_to_string(t3)
    _goml_runtime_core_string_println(t38)
    var t5 int = value.value.a
    var t36 string = _goml_ToString_isize_to_string(t5)
    _goml_runtime_core_string_println(t36)
    var t6 _goml_Wide = ref_get__Wide(value)
    var result _goml_Wide = modify(&t6, 2)
    var t7 int = result.a
    var t34 string = _goml_ToString_isize_to_string(t7)
    _goml_runtime_core_string_println(t34)
    var t9 int = value.value.a
    var t32 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t32)
    var t10 int = result.j
    var t30 string = _goml_ToString_isize_to_string(t10)
    _goml_runtime_core_string_println(t30)
    var t11 _goml_Wide = ref_get__Wide(value)
    var reader func() int = make_reader(&t11, 2)
    var value_1 int = 12
    var place_parent _goml_Wide = ref_get__Wide(value)
    var t21 _goml_Wide = place_parent
    t21.a = value_1
    ref_set__Wide(value, t21)
    var t23 int = reader()
    var t28 string = _goml_ToString_isize_to_string(t23)
    _goml_runtime_core_string_println(t28)
    var t25 int = value.value.a
    var t26 string = _goml_ToString_isize_to_string(t25)
    _goml_runtime_core_string_println(t26)
    return struct{}{}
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

func closure_make_reader_0_apply(env closure_env_make_reader_0) int {
    var t0 int = env.value.a
    return t0
}

func closure_action_0_apply(env closure_env_action_0) struct{} {
    var value *_goml_ref_Wide = env.value
    var value_1 int = 9
    var place_parent _goml_Wide = ref_get__Wide(value)
    var t9 _goml_Wide = place_parent
    t9.a = value_1
    ref_set__Wide(value, t9)
    return struct{}{}
}

func main() {
    main0()
}
