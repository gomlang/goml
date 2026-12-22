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

type closure_env_decorate_run_0 struct {
    ok bool
    prefix string
}

type _goml_Ordering uint8

type _goml_Result__string__string struct {
    _p0 string
    _tag uint8
}

func main0() struct{} {
    var t0 _goml_Result__string__string
    var prefix_1 string = "outer"
    var ok_1 bool = true
    var t18 closure_env_decorate_run_0 = closure_env_decorate_run_0{
        ok: ok_1,
        prefix: prefix_1,
    }
    var run_1 func() _goml_Result__string__string = func() _goml_Result__string__string {
        return closure_decorate_run_0_apply(t18)
    }
    t0 = run_1()
    var t1 string
    switch t0._tag {
    case 0:
        var t14 string = t0._p0
        t1 = "ok " + t14
    case 1:
        var t16 string = t0._p0
        t1 = "err " + t16
    default:
        panic("non-exhaustive match")
    }
    var t12 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t12)
    var t2 _goml_Result__string__string
    var prefix string = "outer"
    var ok bool = false
    var t10 closure_env_decorate_run_0 = closure_env_decorate_run_0{
        ok: ok,
        prefix: prefix,
    }
    var run func() _goml_Result__string__string = func() _goml_Result__string__string {
        return closure_decorate_run_0_apply(t10)
    }
    t2 = run()
    var t3 string
    switch t2._tag {
    case 0:
        var t6 string = t2._p0
        t3 = "ok " + t6
    case 1:
        var t8 string = t2._p0
        t3 = "err " + t8
    default:
        panic("non-exhaustive match")
    }
    var t4 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t4)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func closure_decorate_run_0_apply(env closure_env_decorate_run_0) _goml_Result__string__string {
    var ok bool = env.ok
    var prefix string = env.prefix
    var t0 _goml_Result__string__string
    if ok {
        var t8 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "body",
            _tag: 0,
        }
        t0 = t8
    } else {
        var t9 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "parse failed",
            _tag: 1,
        }
        t0 = t9
    }
    var t1 string
    switch t0._tag {
    case 0:
        t1 = t0._p0
    case 1:
        var t6 string = t0._p0
        return _goml_Result__string__string{
            _p0: t6,
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
    }
    var t3 string = prefix + ":" + t1
    return _goml_Result__string__string{
        _p0: t3,
        _tag: 0,
    }
}

func main() {
    main0()
}
