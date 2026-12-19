package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_ref_int32 struct {
    value int32
}

func ref__int32(value int32) *_goml_ref_int32 {
    return &_goml_ref_int32{
        value: value,
    }
}

func ref_get__int32(reference *_goml_ref_int32) int32 {
    return reference.value
}

func ref_set__int32(reference *_goml_ref_int32, value int32) struct{} {
    reference.value = value
    return struct{}{}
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

type closure_env_main_0 struct {
    signal *_goml_ref_int32
}

type _goml_Ordering uint8

func main0() struct{} {
    var signal *_goml_ref_int32
    var value_1 int32 = 0
    var t7 *_goml_ref_int32 = ref__int32(value_1)
    signal = t7
    var t0 closure_env_main_0 = closure_env_main_0{
        signal: signal,
    }
    var t1 func() struct{} = func() struct{} {
        return closure_main_0_apply(t0)
    }
    go t1()
    Loop_loop0:
    for {
        var t4 int32
        var t6 int32 = ref_get__int32(signal)
        t4 = t6
        var t5 bool = t4 < 1
        if t5 {
            continue
        } else {
            break Loop_loop0
        }
    }
    var value string = "main"
    var t2 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_Ref_i32_set(self *_goml_ref_int32, value int32) struct{} {
    ref_set__int32(self, value)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func closure_main_0_apply(env closure_env_main_0) struct{} {
    var signal *_goml_ref_int32 = env.signal
    _goml_Ref_i32_set(signal, 1)
    return struct{}{}
}

func main() {
    main0()
}
