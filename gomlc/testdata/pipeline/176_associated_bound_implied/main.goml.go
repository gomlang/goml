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

type _goml_TextSource struct {
    value string
}

type _goml_Ordering uint8

func _goml_Label_string_label(self string) string {
    var t0 string = "label:" + self
    return t0
}

func _goml_Source_TextSource_get(self _goml_TextSource) string {
    var t0 string = self.value
    return t0
}

func main0() struct{} {
    var t0 _goml_TextSource = _goml_TextSource{
        value: "goml",
    }
    var t1 string
    var t4 string = _goml_Source_TextSource_get(t0)
    var t5 string = _goml_Label_string_label(t4)
    t1 = t5
    var t2 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
