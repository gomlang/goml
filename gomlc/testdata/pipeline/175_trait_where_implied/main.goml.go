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

type _goml_Worker struct {
    name string
}

type _goml_Station struct {
    worker _goml_Worker
}

type _goml_Ordering uint8

func _goml_Ready_Worker_state(self _goml_Worker) string {
    var t0 string = self.name
    var t1 string = t0 + ":ready"
    return t1
}

func _goml_Service_Worker_Station_get(self _goml_Station) _goml_Worker {
    var t0 _goml_Worker = self.worker
    return t0
}

func main0() struct{} {
    var t0 _goml_Worker = _goml_Worker{
        name: "build",
    }
    var t1 _goml_Station = _goml_Station{
        worker: t0,
    }
    var t2 string
    var t5 _goml_Worker = _goml_Service_Worker_Station_get(t1)
    var t6 string = _goml_Ready_Worker_state(t5)
    t2 = t6
    var t3 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t3)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
