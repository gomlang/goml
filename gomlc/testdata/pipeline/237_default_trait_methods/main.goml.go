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

type _goml_DefaultValue struct {
    name string
}

type _goml_OverrideValue struct {}

type _goml_Ordering uint8

type dyn__Describe_vtable struct {
    name func(any) string
    describe func(any) string
}

type dyn__Describe struct {
    data any
    vtable *dyn__Describe_vtable
}

func dyn__Describe__wrap__DefaultValue__name(self any) string {
    return _goml_Describe_DefaultValue_name(self.(_goml_DefaultValue))
}

func dyn__Describe__wrap__DefaultValue__describe(self any) string {
    return _goml_Describe_DefaultValue_describe(self.(_goml_DefaultValue))
}

func dyn__Describe__vtable__DefaultValue() *dyn__Describe_vtable {
    return &dyn__Describe_vtable{
        name: dyn__Describe__wrap__DefaultValue__name,
        describe: dyn__Describe__wrap__DefaultValue__describe,
    }
}

func _goml_Describe_DefaultValue_name(self _goml_DefaultValue) string {
    return self.name
}

func _goml_Describe_DefaultValue_describe(default_arg _goml_DefaultValue) string {
    var t0 string = _goml_Describe_DefaultValue_name(default_arg)
    return "default:" + t0
}

func main0() struct{} {
    var default_value _goml_DefaultValue = _goml_DefaultValue{
        name: "value",
    }
    var t0 string
    var t14 string = _goml_Describe_DefaultValue_name(default_value)
    t0 = "default:" + t14
    var t12 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t12)
    var t1 string = "generic"
    var t10 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t10)
    var t2 string = "override"
    var t8 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t8)
    var t3 dyn__Describe = dyn__Describe{
        data: default_value,
        vtable: dyn__Describe__vtable__DefaultValue(),
    }
    var t4 string = t3.vtable.describe(t3.data)
    var t5 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t5)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
