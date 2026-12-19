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

type _goml_S struct {}

type _goml_Ordering uint8

type dyn__Display_vtable struct {
    show func(any) string
}

type dyn__Display struct {
    data any
    vtable *dyn__Display_vtable
}

func dyn__Display__wrap__S__show(self any) string {
    return _goml_Display_S_show(self.(_goml_S))
}

func dyn__Display__vtable__S() *dyn__Display_vtable {
    return &dyn__Display_vtable{
        show: dyn__Display__wrap__S__show,
    }
}

func _goml_Display_S_show(self _goml_S) string {
    return "ok"
}

func main0() struct{} {
    var t0 _goml_S = _goml_S{}
    _ = dyn__Display{
        data: t0,
        vtable: dyn__Display__vtable__S(),
    }
    var value string = "ok"
    var t2 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
