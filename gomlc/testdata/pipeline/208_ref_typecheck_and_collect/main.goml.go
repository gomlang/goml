package main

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

type _goml_Ordering uint8

func main0() int32 {
    var value *_goml_ref_int32
    var value_2 int32 = 1
    var t3 *_goml_ref_int32 = ref__int32(value_2)
    value = t3
    var value_1 int32 = 2
    ref_set__int32(value, value_1)
    var t1 int32 = ref_get__int32(value)
    return t1
}

func main() {
    main0()
}
