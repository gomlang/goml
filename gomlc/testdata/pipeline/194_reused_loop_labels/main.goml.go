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

type _goml_Event uint8

const (
    _goml_Open _goml_Event = 0
    _goml_Close _goml_Event = 1
    _goml_Advance _goml_Event = 2
    _goml_Error _goml_Event = 3
)

func main0() struct{} {
    var running *_goml_ref_bool
    var value_4 bool = true
    var t11 *_goml_ref_bool = ref__bool(value_4)
    running = t11
    Loop_loop0:
    for {
        var t2 bool
        var t10 bool = ref_get__bool(running)
        t2 = t10
        if t2 {
            var event _goml_Event = _goml_Open
            Shared_k0:
            for {
                switch event {
                case _goml_Open:
                    var scanning_1 *_goml_ref_bool
                    var value_3 bool = false
                    var t9 *_goml_ref_bool = ref__bool(value_3)
                    scanning_1 = t9
                    Loop_loop2:
                    for {
                        var t7 bool
                        var t8 bool = ref_get__bool(scanning_1)
                        t7 = t8
                        if t7 {
                            continue Loop_loop2
                        } else {
                            break Loop_loop2
                        }
                    }
                    break Shared_k0
                case _goml_Close:
                    break Shared_k0
                case _goml_Advance:
                    break Shared_k0
                case _goml_Error:
                    break Shared_k0
                default:
                    panic("non-exhaustive match")
                }
            }
            var scanning *_goml_ref_bool
            var value_2 bool = false
            var t6 *_goml_ref_bool = ref__bool(value_2)
            scanning = t6
            Loop_loop1:
            for {
                var t4 bool
                var t5 bool = ref_get__bool(scanning)
                t4 = t5
                if t4 {
                    continue
                } else {
                    break Loop_loop1
                }
            }
            var value_1 bool = false
            ref_set__bool(running, value_1)
            continue
        } else {
            break Loop_loop0
        }
    }
    var value string = "ok"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
