package main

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

type _goml_Point struct {
    x int32
    y int32
}

type _goml_Ordering uint8

type _goml_Maybe__i32 uint64

func main0() int32 {
    var t0 int32
    var value int32 = 5
    t0 = value
    var pt _goml_Point
    var y int32 = 7
    var t7 _goml_Point = _goml_Point{
        x: t0,
        y: y,
    }
    pt = t7
    var t1 int32 = pt.x
    var t2 int32
    var t4 int32 = pt.x
    var t5 int32 = pt.y
    var t6 int32 = t4 + t5
    t2 = t6
    var t3 int32 = t1 + t2
    return t3
}

func main() {
    main0()
}
