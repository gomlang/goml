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

type closure_env_f1_f2_f3_f4_0 struct {
    a int32
    b int32
    c int32
    d int32
    x int32
    y int32
    z int32
}

type closure_env_f1_f2_f3_0 struct {
    a int32
    b int32
    c int32
    x int32
    y int32
}

type closure_env_f1_f2_0 struct {
    a int32
    b int32
    x int32
}

type closure_env_f1_0 struct {
    a int32
}

type _goml_Ordering uint8

func main0() struct{} {
    var a int32 = 10
    var t0 closure_env_f1_0 = closure_env_f1_0{
        a: a,
    }
    var f1 func(int32) int32 = func(p0 int32) int32 {
        return closure_f1_0_apply(t0, p0)
    }
    var result int32 = f1(1)
    var t1 string = _goml_ToString_i32_to_string(result)
    _goml_runtime_core_string_println(t1)
    return struct{}{}
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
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

func closure_f1_f2_f3_f4_0_apply(env closure_env_f1_f2_f3_f4_0, w int32) int32 {
    var a int32 = env.a
    var b int32 = env.b
    var c int32 = env.c
    var d int32 = env.d
    var x int32 = env.x
    var y int32 = env.y
    var z int32 = env.z
    var t0 int32 = a + b
    var t1 int32 = t0 + c
    var t2 int32 = t1 + d
    var t3 int32 = t2 + x
    var t4 int32 = t3 + y
    var t5 int32 = t4 + z
    var t6 int32 = t5 + w
    return t6
}

func closure_f1_f2_f3_0_apply(env closure_env_f1_f2_f3_0, z int32) int32 {
    var a int32 = env.a
    var b int32 = env.b
    var c int32 = env.c
    var x int32 = env.x
    var y int32 = env.y
    var d int32 = 40
    var t0 closure_env_f1_f2_f3_f4_0 = closure_env_f1_f2_f3_f4_0{
        a: a,
        b: b,
        c: c,
        d: d,
        x: x,
        y: y,
        z: z,
    }
    var f4 func(int32) int32 = func(p0 int32) int32 {
        return closure_f1_f2_f3_f4_0_apply(t0, p0)
    }
    var t1 int32 = f4(4)
    return t1
}

func closure_f1_f2_0_apply(env closure_env_f1_f2_0, y int32) int32 {
    var a int32 = env.a
    var b int32 = env.b
    var x int32 = env.x
    var c int32 = 30
    var t0 closure_env_f1_f2_f3_0 = closure_env_f1_f2_f3_0{
        a: a,
        b: b,
        c: c,
        x: x,
        y: y,
    }
    var f3 func(int32) int32 = func(p0 int32) int32 {
        return closure_f1_f2_f3_0_apply(t0, p0)
    }
    var t1 int32 = f3(3)
    return t1
}

func closure_f1_0_apply(env closure_env_f1_0, x int32) int32 {
    var a int32 = env.a
    var b int32 = 20
    var t0 closure_env_f1_f2_0 = closure_env_f1_f2_0{
        a: a,
        b: b,
        x: x,
    }
    var f2 func(int32) int32 = func(p0 int32) int32 {
        return closure_f1_f2_0_apply(t0, p0)
    }
    var t1 int32 = f2(2)
    return t1
}

func main() {
    main0()
}
