package main

type _goml_vec_uint8 struct {
    items []uint8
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

type _goml_Values struct {}

type _goml_Ordering uint8

type _goml_Option__i32 uint64

func main0() struct{} {
    return struct{}{}
}

func main() {
    main0()
}
