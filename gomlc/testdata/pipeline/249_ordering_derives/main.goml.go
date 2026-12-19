package main

import (
    _goml_os "os"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_int_hash(x int) uint64 {
    return uint64(x)
}

func _goml_runtime_core_string_hash(s string) uint64 {
    var h uint64 = 14695981039346656037
    var i int = 0
    for {
        if i >= int(len(s)) {
            break
        }
        h = h * 1099511628211 + uint64(s[i])
        i = i + 1
    }
    return h
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

func array_get__2_int(arr [2]int, index int) int {
    return arr[index]
}

func array_get__3_int(arr [3]int, index int) int {
    return arr[index]
}

type _goml_vec_int struct {
    items []int
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_len__int(vec *_goml_vec_int) int {
    return int(len(vec.items))
}

type _goml_vec_uint8 struct {
    items []uint8
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_entry_7Vec_int_string struct {
    active bool
    key *_goml_vec_int
    value string
}

type _goml_map_7Vec_int_string struct {
    buckets map[uint64][]_goml_entry_7Vec_int_string
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__7Vec_int_string() *_goml_map_7Vec_int_string {
    return &_goml_map_7Vec_int_string{
        buckets: make(map[uint64][]_goml_entry_7Vec_int_string),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__7Vec_int_string(m *_goml_map_7Vec_int_string, key *_goml_vec_int) (string, bool, int, uint64) {
    if m == nil {
        var zero string
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_Vec_isize_hash(key)
    var bucket []_goml_entry_7Vec_int_string = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_7Vec_int_string = bucket[i]
        if entry.active && _goml_PartialEq_Vec_isize_eq(entry.key, key) {
            return entry.value, true, i, h
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    var zero string
    return zero, false, reuse_index, h
}

func hashmap_get__7Vec_int_string(m *_goml_map_7Vec_int_string, key *_goml_vec_int) _goml_Option__string {
    var value string
    var ok bool
    value, ok, _, _ = hashmap_lookup__7Vec_int_string(m, key)
    if ok {
        return _goml_Option__string{
            _tag: 1,
            _p0: value,
        }
    }
    return _goml_Option__string{
        _tag: 0,
    }
}

func hashmap_set__7Vec_int_string(m *_goml_map_7Vec_int_string, key *_goml_vec_int, value string) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_Vec_isize_hash(key)
    var bucket []_goml_entry_7Vec_int_string = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_7Vec_int_string = bucket[i]
        if entry.active && _goml_PartialEq_Vec_isize_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_7Vec_int_string{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_7Vec_int_string{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_17Tuple2_int_string_string struct {
    active bool
    key _goml_Tuple2_int_string
    value string
}

type _goml_map_17Tuple2_int_string_string struct {
    buckets map[uint64][]_goml_entry_17Tuple2_int_string_string
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__17Tuple2_int_string_string() *_goml_map_17Tuple2_int_string_string {
    return &_goml_map_17Tuple2_int_string_string{
        buckets: make(map[uint64][]_goml_entry_17Tuple2_int_string_string),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__17Tuple2_int_string_string(m *_goml_map_17Tuple2_int_string_string, key _goml_Tuple2_int_string) (string, bool, int, uint64) {
    if m == nil {
        var zero string
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_isize_string_hash(key)
    var bucket []_goml_entry_17Tuple2_int_string_string = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_17Tuple2_int_string_string = bucket[i]
        if entry.active && _goml_PartialEq_isize_string_eq(entry.key, key) {
            return entry.value, true, i, h
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    var zero string
    return zero, false, reuse_index, h
}

func hashmap_get__17Tuple2_int_string_string(m *_goml_map_17Tuple2_int_string_string, key _goml_Tuple2_int_string) _goml_Option__string {
    var value string
    var ok bool
    value, ok, _, _ = hashmap_lookup__17Tuple2_int_string_string(m, key)
    if ok {
        return _goml_Option__string{
            _tag: 1,
            _p0: value,
        }
    }
    return _goml_Option__string{
        _tag: 0,
    }
}

func hashmap_set__17Tuple2_int_string_string(m *_goml_map_17Tuple2_int_string_string, key _goml_Tuple2_int_string, value string) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_isize_string_hash(key)
    var bucket []_goml_entry_17Tuple2_int_string_string = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_17Tuple2_int_string_string = bucket[i]
        if entry.active && _goml_PartialEq_isize_string_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_17Tuple2_int_string_string{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_17Tuple2_int_string_string{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_entry_10Array2_int_string struct {
    active bool
    key [2]int
    value string
}

type _goml_map_10Array2_int_string struct {
    buckets map[uint64][]_goml_entry_10Array2_int_string
    hashes []uint64
    membershipVersion uint64
    len int
}

func hashmap_new__10Array2_int_string() *_goml_map_10Array2_int_string {
    return &_goml_map_10Array2_int_string{
        buckets: make(map[uint64][]_goml_entry_10Array2_int_string),
        len: 0,
        hashes: nil,
    }
}

func hashmap_lookup__10Array2_int_string(m *_goml_map_10Array2_int_string, key [2]int) (string, bool, int, uint64) {
    if m == nil {
        var zero string
        return zero, false, -1, 0
    }
    var h uint64 = _goml_Hash_isize_2_hash(key)
    var bucket []_goml_entry_10Array2_int_string = m.buckets[h]
    var i int = 0
    var reuse_index int = -1
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_10Array2_int_string = bucket[i]
        if entry.active && _goml_PartialEq_isize_2_eq(entry.key, key) {
            return entry.value, true, i, h
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    var zero string
    return zero, false, reuse_index, h
}

func hashmap_get__10Array2_int_string(m *_goml_map_10Array2_int_string, key [2]int) _goml_Option__string {
    var value string
    var ok bool
    value, ok, _, _ = hashmap_lookup__10Array2_int_string(m, key)
    if ok {
        return _goml_Option__string{
            _tag: 1,
            _p0: value,
        }
    }
    return _goml_Option__string{
        _tag: 0,
    }
}

func hashmap_set__10Array2_int_string(m *_goml_map_10Array2_int_string, key [2]int, value string) struct{} {
    var reuse_index int = -1
    if m == nil {
        return struct{}{}
    }
    var h uint64 = _goml_Hash_isize_2_hash(key)
    var bucket []_goml_entry_10Array2_int_string = m.buckets[h]
    if len(bucket) == 0 {
        m.hashes = append(m.hashes, h)
    }
    var i int = 0
    for {
        if i >= int(len(bucket)) {
            break
        }
        var entry _goml_entry_10Array2_int_string = bucket[i]
        if entry.active && _goml_PartialEq_isize_2_eq(entry.key, key) {
            bucket[i].value = value
            return struct{}{}
        }
        if !entry.active && reuse_index < 0 {
            reuse_index = i
        }
        i = i + 1
    }
    if reuse_index >= 0 {
        bucket[reuse_index] = _goml_entry_10Array2_int_string{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    bucket = append(bucket, _goml_entry_10Array2_int_string{
        active: true,
        key: key,
        value: value,
    })
    m.buckets[h] = bucket
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_Tuple2_int_string struct {
    _0 int
    _1 string
}

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
}

type _goml_Tuple2_float64_float64 struct {
    _0 float64
    _1 float64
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

type _goml_Version struct {
    major int
    minor int
}

type _goml_MaybeNumber struct {
    value float64
}

type _goml_NoTraits struct {}

type _goml_GenericPair__isize struct {
    first int
    second int
    nested *_goml_vec_int
}

type _goml_Ordering uint8

const (
    _goml_Less _goml_Ordering = 0
    _goml_Equal _goml_Ordering = 1
    _goml_Greater _goml_Ordering = 2
)

type _goml_Level struct {
    _p0 int
    _p1 int
    _tag uint8
}

type _goml_PartialLevel struct {
    _p0 float64
    _tag uint8
}

type _goml_Option__Ordering struct {
    _p0 _goml_Ordering
    _tag uint8
}

type _goml_Phantom__NoTraits uint8

const (
    _goml_First _goml_Phantom__NoTraits = 0
    _goml_Second _goml_Phantom__NoTraits = 1
)

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Result__isize__string struct {
    _p1 string
    _p0 int
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

func std_cmp_PartialOrd_Version_partial_cmp(self _goml_Version, other _goml_Version) _goml_Option__Ordering {
    var t0 int = self.major
    var t1 int = other.major
    var t2 _goml_Ordering
    var t12 bool = t0 < t1
    var t13 _goml_Ordering
    if t12 {
        t13 = _goml_Less
    } else {
        var t14 bool = t0 > t1
        if t14 {
            t13 = _goml_Greater
        } else {
            t13 = _goml_Equal
        }
    }
    t2 = t13
    switch t2 {
    case _goml_Equal:
        var t3 int = self.minor
        var t4 int = other.minor
        var t5 _goml_Ordering
        var t8 bool = t3 < t4
        var t9 _goml_Ordering
        if t8 {
            t9 = _goml_Less
        } else {
            var t10 bool = t3 > t4
            if t10 {
                t9 = _goml_Greater
            } else {
                t9 = _goml_Equal
            }
        }
        t5 = t9
        switch t5 {
        case _goml_Equal:
            var t6 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Equal,
                _tag: 1,
            }
            return t6
        default:
            var t7 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: t5,
                _tag: 1,
            }
            return t7
        }
    default:
        var t11 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: t2,
            _tag: 1,
        }
        return t11
    }
}

func std_cmp_PartialOrd_Version_lt(default_arg _goml_Version, default_arg_1 _goml_Version) bool {
    var t0 _goml_Option__Ordering = std_cmp_PartialOrd_Version_partial_cmp(default_arg, default_arg_1)
    switch t0._tag {
    case 0:
        return false
    case 1:
        var t1 _goml_Ordering = t0._p0
        var t2 bool = _goml_PartialEq_Ordering_eq(t1, _goml_Less)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_Ord_Version_cmp(self _goml_Version, other _goml_Version) _goml_Ordering {
    var t0 int = self.major
    var t1 int = other.major
    var ordering _goml_Ordering
    var t8 bool = t0 < t1
    if t8 {
        ordering = _goml_Less
    } else {
        var t9 bool = t0 > t1
        if t9 {
            ordering = _goml_Greater
        } else {
            ordering = _goml_Equal
        }
    }
    var t2 bool
    switch ordering {
    case _goml_Less:
        t2 = false
    case _goml_Equal:
        t2 = true
    case _goml_Greater:
        t2 = false
    default:
        panic("non-exhaustive match")
    }
    if t2 {
        var t3 int = self.minor
        var t4 int = other.minor
        var ordering_1 _goml_Ordering
        var t6 bool = t3 < t4
        if t6 {
            ordering_1 = _goml_Less
        } else {
            var t7 bool = t3 > t4
            if t7 {
                ordering_1 = _goml_Greater
            } else {
                ordering_1 = _goml_Equal
            }
        }
        var t5 bool
        switch ordering_1 {
        case _goml_Less:
            t5 = false
        case _goml_Equal:
            t5 = true
        case _goml_Greater:
            t5 = false
        default:
            panic("non-exhaustive match")
        }
        if t5 {
            return _goml_Equal
        } else {
            return ordering_1
        }
    } else {
        return ordering
    }
}

func std_cmp_PartialOrd_Level_partial_cmp(self _goml_Level, other _goml_Level) _goml_Option__Ordering {
    var t0 int
    switch self._tag {
    case 0:
        t0 = 0
    case 1:
        t0 = 1
    case 2:
        t0 = 2
    default:
        panic("non-exhaustive match")
    }
    var t1 int
    switch other._tag {
    case 0:
        t1 = 0
    case 1:
        t1 = 1
    case 2:
        t1 = 2
    default:
        panic("non-exhaustive match")
    }
    var t2 bool = t0 < t1
    if t2 {
        var t3 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: _goml_Less,
            _tag: 1,
        }
        return t3
    } else {
        var t4 bool = t0 > t1
        if t4 {
            var t5 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Greater,
                _tag: 1,
            }
            return t5
        } else {
            switch other._tag {
            case 0:
                switch self._tag {
                case 0:
                    var t6 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t6
                default:
                    var t7 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t7
                }
            case 1:
                var t8 int = other._p0
                var t9 int = other._p1
                switch self._tag {
                case 1:
                    var t10 int = self._p0
                    var t11 int = self._p1
                    var t12 _goml_Ordering
                    var t20 bool = t10 < t8
                    var t21 _goml_Ordering
                    if t20 {
                        t21 = _goml_Less
                    } else {
                        var t22 bool = t10 > t8
                        if t22 {
                            t21 = _goml_Greater
                        } else {
                            t21 = _goml_Equal
                        }
                    }
                    t12 = t21
                    switch t12 {
                    case _goml_Equal:
                        var t13 _goml_Ordering
                        var t16 bool = t11 < t9
                        var t17 _goml_Ordering
                        if t16 {
                            t17 = _goml_Less
                        } else {
                            var t18 bool = t11 > t9
                            if t18 {
                                t17 = _goml_Greater
                            } else {
                                t17 = _goml_Equal
                            }
                        }
                        t13 = t17
                        switch t13 {
                        case _goml_Equal:
                            var t14 _goml_Option__Ordering = _goml_Option__Ordering{
                                _p0: _goml_Equal,
                                _tag: 1,
                            }
                            return t14
                        default:
                            var t15 _goml_Option__Ordering = _goml_Option__Ordering{
                                _p0: t13,
                                _tag: 1,
                            }
                            return t15
                        }
                    default:
                        var t19 _goml_Option__Ordering = _goml_Option__Ordering{
                            _p0: t12,
                            _tag: 1,
                        }
                        return t19
                    }
                default:
                    var t23 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t23
                }
            case 2:
                var t24 int = other._p0
                var t25 int = other._p1
                switch self._tag {
                case 2:
                    var t26 int = self._p0
                    var t27 int = self._p1
                    var t28 _goml_Ordering
                    var t36 bool = t26 < t24
                    var t37 _goml_Ordering
                    if t36 {
                        t37 = _goml_Less
                    } else {
                        var t38 bool = t26 > t24
                        if t38 {
                            t37 = _goml_Greater
                        } else {
                            t37 = _goml_Equal
                        }
                    }
                    t28 = t37
                    switch t28 {
                    case _goml_Equal:
                        var t29 _goml_Ordering
                        var t32 bool = t27 < t25
                        var t33 _goml_Ordering
                        if t32 {
                            t33 = _goml_Less
                        } else {
                            var t34 bool = t27 > t25
                            if t34 {
                                t33 = _goml_Greater
                            } else {
                                t33 = _goml_Equal
                            }
                        }
                        t29 = t33
                        switch t29 {
                        case _goml_Equal:
                            var t30 _goml_Option__Ordering = _goml_Option__Ordering{
                                _p0: _goml_Equal,
                                _tag: 1,
                            }
                            return t30
                        default:
                            var t31 _goml_Option__Ordering = _goml_Option__Ordering{
                                _p0: t29,
                                _tag: 1,
                            }
                            return t31
                        }
                    default:
                        var t35 _goml_Option__Ordering = _goml_Option__Ordering{
                            _p0: t28,
                            _tag: 1,
                        }
                        return t35
                    }
                default:
                    var t39 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t39
                }
            default:
                panic("non-exhaustive match")
            }
        }
    }
}

func std_cmp_PartialOrd_Level_lt(default_arg _goml_Level, default_arg_1 _goml_Level) bool {
    var t0 _goml_Option__Ordering = std_cmp_PartialOrd_Level_partial_cmp(default_arg, default_arg_1)
    switch t0._tag {
    case 0:
        return false
    case 1:
        var t1 _goml_Ordering = t0._p0
        var t2 bool = _goml_PartialEq_Ordering_eq(t1, _goml_Less)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_Ord_Level_cmp(self _goml_Level, other _goml_Level) _goml_Ordering {
    var t0 int
    switch self._tag {
    case 0:
        t0 = 0
    case 1:
        t0 = 1
    case 2:
        t0 = 2
    default:
        panic("non-exhaustive match")
    }
    var t1 int
    switch other._tag {
    case 0:
        t1 = 0
    case 1:
        t1 = 1
    case 2:
        t1 = 2
    default:
        panic("non-exhaustive match")
    }
    var t2 bool = t0 < t1
    if t2 {
        return _goml_Less
    } else {
        var t3 bool = t0 > t1
        if t3 {
            return _goml_Greater
        } else {
            switch other._tag {
            case 0:
                switch self._tag {
                case 0:
                    return _goml_Equal
                default:
                    return _goml_Equal
                }
            case 1:
                var t4 int = other._p0
                var t5 int = other._p1
                switch self._tag {
                case 1:
                    var t6 int = self._p0
                    var t7 int = self._p1
                    var ordering _goml_Ordering
                    var t12 bool = t6 < t4
                    if t12 {
                        ordering = _goml_Less
                    } else {
                        var t13 bool = t6 > t4
                        if t13 {
                            ordering = _goml_Greater
                        } else {
                            ordering = _goml_Equal
                        }
                    }
                    var t8 bool
                    switch ordering {
                    case _goml_Less:
                        t8 = false
                    case _goml_Equal:
                        t8 = true
                    case _goml_Greater:
                        t8 = false
                    default:
                        panic("non-exhaustive match")
                    }
                    if t8 {
                        var ordering_1 _goml_Ordering
                        var t10 bool = t7 < t5
                        if t10 {
                            ordering_1 = _goml_Less
                        } else {
                            var t11 bool = t7 > t5
                            if t11 {
                                ordering_1 = _goml_Greater
                            } else {
                                ordering_1 = _goml_Equal
                            }
                        }
                        var t9 bool
                        switch ordering_1 {
                        case _goml_Less:
                            t9 = false
                        case _goml_Equal:
                            t9 = true
                        case _goml_Greater:
                            t9 = false
                        default:
                            panic("non-exhaustive match")
                        }
                        if t9 {
                            return _goml_Equal
                        } else {
                            return ordering_1
                        }
                    } else {
                        return ordering
                    }
                default:
                    return _goml_Equal
                }
            case 2:
                var t14 int = other._p0
                var t15 int = other._p1
                switch self._tag {
                case 2:
                    var t16 int = self._p0
                    var t17 int = self._p1
                    var ordering_2 _goml_Ordering = std_cmp_Ord_isize_cmp(t16, t14)
                    var t18 bool = _goml_PartialEq_Ordering_eq(ordering_2, _goml_Equal)
                    if t18 {
                        var ordering_3 _goml_Ordering = std_cmp_Ord_isize_cmp(t17, t15)
                        var t19 bool
                        switch ordering_3 {
                        case _goml_Less:
                            t19 = false
                        case _goml_Equal:
                            t19 = true
                        case _goml_Greater:
                            t19 = false
                        default:
                            panic("non-exhaustive match")
                        }
                        if t19 {
                            return _goml_Equal
                        } else {
                            return ordering_3
                        }
                    } else {
                        return ordering_2
                    }
                default:
                    return _goml_Equal
                }
            default:
                panic("non-exhaustive match")
            }
        }
    }
}

func _goml_PartialEq_MaybeNumber_eq(self _goml_MaybeNumber, other _goml_MaybeNumber) bool {
    var t0 float64 = self.value
    var t1 float64 = other.value
    var t2 bool = t0 == t1
    return t2
}

func std_cmp_PartialOrd_MaybeNumber_partial_cmp(self _goml_MaybeNumber, other _goml_MaybeNumber) _goml_Option__Ordering {
    var t0 float64 = self.value
    var t1 float64 = other.value
    var t2 _goml_Ordering
    var t5 bool = t0 < t1
    if t5 {
        t2 = _goml_Less
    } else {
        var t6 bool = t0 > t1
        if t6 {
            t2 = _goml_Greater
        } else {
            var t7 bool = t0 == t1
            if t7 {
                t2 = _goml_Equal
            } else {
                return _goml_Option__Ordering{
                    _tag: 0,
                }
            }
        }
    }
    switch t2 {
    case _goml_Equal:
        var t3 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: _goml_Equal,
            _tag: 1,
        }
        return t3
    default:
        var t4 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: t2,
            _tag: 1,
        }
        return t4
    }
}

func std_cmp_PartialOrd_PartialLevel_partial_cmp(self _goml_PartialLevel, other _goml_PartialLevel) _goml_Option__Ordering {
    var t0 int
    switch self._tag {
    case 0:
        t0 = 0
    case 1:
        t0 = 1
    default:
        panic("non-exhaustive match")
    }
    var t1 int
    switch other._tag {
    case 0:
        t1 = 0
    case 1:
        t1 = 1
    default:
        panic("non-exhaustive match")
    }
    var t2 bool = t0 < t1
    if t2 {
        var t3 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: _goml_Less,
            _tag: 1,
        }
        return t3
    } else {
        var t4 bool = t0 > t1
        if t4 {
            var t5 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Greater,
                _tag: 1,
            }
            return t5
        } else {
            switch other._tag {
            case 0:
                var t6 float64 = other._p0
                switch self._tag {
                case 0:
                    var t7 float64 = self._p0
                    var t8 _goml_Ordering
                    var t11 bool = t7 < t6
                    if t11 {
                        t8 = _goml_Less
                    } else {
                        var t12 bool = t7 > t6
                        if t12 {
                            t8 = _goml_Greater
                        } else {
                            var t13 bool = t7 == t6
                            if t13 {
                                t8 = _goml_Equal
                            } else {
                                return _goml_Option__Ordering{
                                    _tag: 0,
                                }
                            }
                        }
                    }
                    switch t8 {
                    case _goml_Equal:
                        var t9 _goml_Option__Ordering = _goml_Option__Ordering{
                            _p0: _goml_Equal,
                            _tag: 1,
                        }
                        return t9
                    default:
                        var t10 _goml_Option__Ordering = _goml_Option__Ordering{
                            _p0: t8,
                            _tag: 1,
                        }
                        return t10
                    }
                default:
                    var t14 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t14
                }
            case 1:
                switch self._tag {
                case 1:
                    var t15 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t15
                default:
                    var t16 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t16
                }
            default:
                panic("non-exhaustive match")
            }
        }
    }
}

func ordering_name(value _goml_Ordering) string {
    switch value {
    case _goml_Less:
        return "less"
    case _goml_Equal:
        return "equal"
    case _goml_Greater:
        return "greater"
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var first _goml_Version = _goml_Version{
        major: 1,
        minor: 9,
    }
    var second _goml_Version = _goml_Version{
        major: 2,
        minor: 0,
    }
    var t0 bool = std_cmp_PartialOrd_Version_lt(first, second)
    var t1 string = _goml_ToString_bool_to_string(t0)
    println__T_string(t1)
    var t2 _goml_Ordering = std_cmp_Ord_Version_cmp(first, second)
    var t3 string = ordering_name(t2)
    println__T_string(t3)
    var t4 _goml_Level = _goml_Level{
        _p0: 0,
        _p1: 0,
        _tag: 1,
    }
    var t5 bool = std_cmp_PartialOrd_Level_lt(_goml_Level{
        _tag: 0,
    }, t4)
    var t6 string = _goml_ToString_bool_to_string(t5)
    println__T_string(t6)
    var t7 _goml_Level = _goml_Level{
        _p0: 1,
        _p1: 9,
        _tag: 1,
    }
    var t8 _goml_Level = _goml_Level{
        _p0: 2,
        _p1: 0,
        _tag: 1,
    }
    var t9 bool = std_cmp_PartialOrd_Level_lt(t7, t8)
    var t10 string = _goml_ToString_bool_to_string(t9)
    println__T_string(t10)
    var t11 _goml_Level = _goml_Level{
        _p0: 3,
        _p1: 1,
        _tag: 2,
    }
    var t12 _goml_Level = _goml_Level{
        _p0: 3,
        _p1: 1,
        _tag: 2,
    }
    var t13 _goml_Ordering = std_cmp_Ord_Level_cmp(t11, t12)
    var t14 string = ordering_name(t13)
    println__T_string(t14)
    var zero float64 = 0
    var t15 float64 = zero / zero
    var nan _goml_MaybeNumber = _goml_MaybeNumber{
        value: t15,
    }
    var t16 bool = _goml_PartialEq_MaybeNumber_eq(nan, nan)
    var t17 string = _goml_ToString_bool_to_string(t16)
    println__T_string(t17)
    var t18 _goml_Option__Ordering = std_cmp_PartialOrd_MaybeNumber_partial_cmp(nan, nan)
    var t19 bool = _goml_Option_Ordering_is_none(t18)
    var t20 string = _goml_ToString_bool_to_string(t19)
    println__T_string(t20)
    var t21 [1]int = [1]int{3}
    var t22 *_goml_vec_int = func(values [1]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [1]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t21)
    var generic_first _goml_GenericPair__isize = _goml_GenericPair__isize{
        first: 1,
        second: 2,
        nested: t22,
    }
    var t23 [1]int = [1]int{0}
    var t24 *_goml_vec_int = func(values [1]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [1]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t23)
    var generic_second _goml_GenericPair__isize = _goml_GenericPair__isize{
        first: 1,
        second: 3,
        nested: t24,
    }
    var t25 bool = std_cmp_PartialOrd_GenericPair_isize_lt(generic_first, generic_second)
    var t26 string = _goml_ToString_bool_to_string(t25)
    println__T_string(t26)
    var phantom_first _goml_Phantom__NoTraits = _goml_First
    var phantom_second _goml_Phantom__NoTraits = _goml_Second
    var t27 bool = std_cmp_PartialOrd_Phantom_NoTraits_lt(phantom_first, phantom_second)
    var t28 string = _goml_ToString_bool_to_string(t27)
    println__T_string(t28)
    var t29 float64 = zero / zero
    var partial_nan _goml_PartialLevel = _goml_PartialLevel{
        _p0: t29,
        _tag: 0,
    }
    var t30 _goml_Option__Ordering = std_cmp_PartialOrd_PartialLevel_partial_cmp(partial_nan, partial_nan)
    var t31 bool = _goml_Option_Ordering_is_none(t30)
    var t32 string = _goml_ToString_bool_to_string(t31)
    println__T_string(t32)
    var t33 [2]int = [2]int{1, 2}
    var first_values *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t33)
    var t34 [2]int = [2]int{1, 3}
    var second_values *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t34)
    var t35 bool = std_cmp_PartialOrd_Vec_isize_lt(first_values, second_values)
    var t36 string = _goml_ToString_bool_to_string(t35)
    println__T_string(t36)
    var t37 _goml_Option__isize = _goml_Option__isize{
        _p0: 2,
        _tag: 1,
    }
    var t38 _goml_Option__isize = _goml_Option__isize{
        _p0: 3,
        _tag: 1,
    }
    var t39 bool = std_cmp_PartialOrd_Option_isize_lt(t37, t38)
    var t40 string = _goml_ToString_bool_to_string(t39)
    println__T_string(t40)
    var ok _goml_Result__isize__string = _goml_Result__isize__string{
        _p0: 1,
        _tag: 0,
    }
    var error_ _goml_Result__isize__string = _goml_Result__isize__string{
        _p1: "error",
        _tag: 1,
    }
    var t41 bool = std_cmp_PartialOrd_Result_isize_string_lt(ok, error_)
    var t42 string = _goml_ToString_bool_to_string(t41)
    println__T_string(t42)
    var t43 []int = _goml_Vec_isize_slice(first_values, 0, 2)
    var t44 []int = _goml_Vec_isize_slice(second_values, 0, 2)
    var t45 bool = std_cmp_PartialOrd_Slice_isize_lt(t43, t44)
    var t46 string = _goml_ToString_bool_to_string(t45)
    println__T_string(t46)
    var values *_goml_map_7Vec_int_string = _goml_HashMap_Vec_isize_string_new()
    _goml_HashMap_Vec_isize_string_set(values, first_values, "vector")
    var t47 [2]int = [2]int{1, 2}
    var t48 *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t47)
    var t49 _goml_Option__string = _goml_HashMap_Vec_isize_string_get(values, t48)
    var t50 string = _goml_Option_string_unwrap_or(t49, "missing")
    println__T_string(t50)
    var default_tuple _goml_Tuple2_int_string = _goml_Default_isize_string_default()
    var t51 int = default_tuple._0
    var t52 int = 0
    var t53 bool = _goml_PartialEq_isize_eq(t51, t52)
    var t54 bool
    if t53 {
        var t109 string = default_tuple._1
        var t110 string = ""
        var t111 bool = t109 == t110
        t54 = t111
    } else {
        t54 = false
    }
    var t55 string = _goml_ToString_bool_to_string(t54)
    println__T_string(t55)
    var default_array [3]int = _goml_Default_isize_3_default()
    var _eq_rhs [3]int = [3]int{0, 0, 0}
    var t56 int = array_get__3_int(default_array, 0)
    var t57 int = array_get__3_int(_eq_rhs, 0)
    var t58 bool = _goml_PartialEq_isize_eq(t56, t57)
    var t59 bool
    if t58 {
        var t102 int = array_get__3_int(default_array, 1)
        var t103 int = array_get__3_int(_eq_rhs, 1)
        var t104 bool
        var t108 bool = t102 == t103
        t104 = t108
        if t104 {
            var t105 int = array_get__3_int(default_array, 2)
            var t106 int = array_get__3_int(_eq_rhs, 2)
            var t107 bool = t105 == t106
            t59 = t107
        } else {
            t59 = false
        }
    } else {
        t59 = false
    }
    var t60 string = _goml_ToString_bool_to_string(t59)
    println__T_string(t60)
    var t61 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 1,
        _1: 2,
    }
    var t62 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 1,
        _1: 3,
    }
    var t63 bool = std_cmp_PartialOrd_isize_isize_lt(t61, t62)
    var t64 string = _goml_ToString_bool_to_string(t63)
    var t100 string = _goml_ToString_string_to_string(t64)
    _goml_runtime_core_string_println(t100)
    var t65 [2]int = [2]int{1, 2}
    var t66 [2]int = [2]int{1, 3}
    var t67 _goml_Ordering = std_cmp_Ord_isize_2_cmp(t65, t66)
    var t68 string = ordering_name(t67)
    var t98 string = _goml_ToString_string_to_string(t68)
    _goml_runtime_core_string_println(t98)
    var t69 float64 = zero / zero
    var tuple_nan _goml_Tuple2_float64_float64 = _goml_Tuple2_float64_float64{
        _0: 0,
        _1: t69,
    }
    var t70 _goml_Option__Ordering = std_cmp_PartialOrd_f64_f64_partial_cmp(tuple_nan, tuple_nan)
    var t71 bool
    var t96 bool = _goml_Option_Ordering_is_some(t70)
    var t97 bool = !t96
    t71 = t97
    var t72 string
    var t95 string = _goml_runtime_core_bool_to_string(t71)
    t72 = t95
    var t93 string = _goml_ToString_string_to_string(t72)
    _goml_runtime_core_string_println(t93)
    var tuple_values *_goml_map_17Tuple2_int_string_string
    var t92 *_goml_map_17Tuple2_int_string_string = hashmap_new__17Tuple2_int_string_string()
    tuple_values = t92
    var t73 _goml_Tuple2_int_string = _goml_Tuple2_int_string{
        _0: 1,
        _1: "one",
    }
    var value_1 string = "tuple"
    hashmap_set__17Tuple2_int_string_string(tuple_values, t73, value_1)
    var t74 _goml_Tuple2_int_string = _goml_Tuple2_int_string{
        _0: 1,
        _1: "one",
    }
    var t75 _goml_Option__string
    var t90 _goml_Option__string = hashmap_get__17Tuple2_int_string_string(tuple_values, t74)
    t75 = t90
    var t76 string
    var fallback_1 string = "missing"
    switch t75._tag {
    case 0:
        t76 = fallback_1
    case 1:
        var t89 string = t75._p0
        t76 = t89
    default:
        panic("non-exhaustive match")
    }
    var t87 string = _goml_ToString_string_to_string(t76)
    _goml_runtime_core_string_println(t87)
    var array_values *_goml_map_10Array2_int_string
    var t86 *_goml_map_10Array2_int_string = hashmap_new__10Array2_int_string()
    array_values = t86
    var t77 [2]int = [2]int{1, 2}
    var value string = "array"
    hashmap_set__10Array2_int_string(array_values, t77, value)
    var t78 [2]int = [2]int{1, 2}
    var t79 _goml_Option__string
    var t84 _goml_Option__string = hashmap_get__10Array2_int_string(array_values, t78)
    t79 = t84
    var t80 string
    var fallback string = "missing"
    switch t79._tag {
    case 0:
        t80 = fallback
    case 1:
        var t83 string = t79._p0
        t80 = t83
    default:
        panic("non-exhaustive match")
    }
    var t81 string = _goml_ToString_string_to_string(t80)
    _goml_runtime_core_string_println(t81)
    return struct{}{}
}

func _goml_PartialEq_isize_eq(self int, other int) bool {
    var t0 bool = self == other
    return t0
}

func std_cmp_Ord_isize_cmp(self int, other int) _goml_Ordering {
    var t0 bool = self < other
    if t0 {
        return _goml_Less
    } else {
        var t1 bool = self > other
        if t1 {
            return _goml_Greater
        } else {
            return _goml_Equal
        }
    }
}

func _goml_PartialEq_Ordering_eq(self _goml_Ordering, other _goml_Ordering) bool {
    if self <= _goml_Greater {
        return other == self
    } else {
        panic("non-exhaustive match")
    }
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_Option_Ordering_is_none(self _goml_Option__Ordering) bool {
    var t0 bool
    switch self._tag {
    case 0:
        t0 = false
    case 1:
        t0 = true
    default:
        panic("non-exhaustive match")
    }
    var t1 bool = !t0
    return t1
}

func std_cmp_PartialOrd_GenericPair_isize_lt(default_arg _goml_GenericPair__isize, default_arg_1 _goml_GenericPair__isize) bool {
    var t0 _goml_Option__Ordering = std_cmp_PartialOrd_GenericPair_isize_partial_cmp(default_arg, default_arg_1)
    switch t0._tag {
    case 0:
        return false
    case 1:
        var t1 _goml_Ordering = t0._p0
        var t2 bool = _goml_PartialEq_Ordering_eq(t1, _goml_Less)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_PartialOrd_Phantom_NoTraits_lt(default_arg _goml_Phantom__NoTraits, default_arg_1 _goml_Phantom__NoTraits) bool {
    var t0 _goml_Option__Ordering = std_cmp_PartialOrd_Phantom_NoTraits_partial_cmp(default_arg, default_arg_1)
    switch t0._tag {
    case 0:
        return false
    case 1:
        var t1 _goml_Ordering = t0._p0
        var t2 bool = _goml_PartialEq_Ordering_eq(t1, _goml_Less)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_PartialOrd_Vec_isize_lt(default_arg *_goml_vec_int, default_arg_1 *_goml_vec_int) bool {
    var t0 _goml_Option__Ordering = std_cmp_PartialOrd_Vec_isize_partial_cmp(default_arg, default_arg_1)
    switch t0._tag {
    case 0:
        return false
    case 1:
        var t1 _goml_Ordering = t0._p0
        var t2 bool = _goml_PartialEq_Ordering_eq(t1, _goml_Less)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_PartialOrd_Option_isize_lt(default_arg _goml_Option__isize, default_arg_1 _goml_Option__isize) bool {
    var t0 _goml_Option__Ordering = std_cmp_PartialOrd_Option_isize_partial_cmp(default_arg, default_arg_1)
    switch t0._tag {
    case 0:
        return false
    case 1:
        var t1 _goml_Ordering = t0._p0
        var t2 bool = _goml_PartialEq_Ordering_eq(t1, _goml_Less)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_PartialOrd_Result_isize_string_lt(default_arg _goml_Result__isize__string, default_arg_1 _goml_Result__isize__string) bool {
    var t0 _goml_Option__Ordering = std_cmp_PartialOrd_Result_isize_string_partial_cmp(default_arg, default_arg_1)
    switch t0._tag {
    case 0:
        return false
    case 1:
        var t1 _goml_Ordering = t0._p0
        var t2 bool = _goml_PartialEq_Ordering_eq(t1, _goml_Less)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Vec_isize_slice(self *_goml_vec_int, start int, end int) []int {
    var t0 []int = func(p0 *_goml_vec_int, p1 int, p2 int) []int {
        var view []int = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(self, start, end)
    return t0
}

func std_cmp_PartialOrd_Slice_isize_lt(default_arg []int, default_arg_1 []int) bool {
    var t0 _goml_Option__Ordering = std_cmp_PartialOrd_Slice_isize_partial_cmp(default_arg, default_arg_1)
    switch t0._tag {
    case 0:
        return false
    case 1:
        var t1 _goml_Ordering = t0._p0
        var t2 bool = _goml_PartialEq_Ordering_eq(t1, _goml_Less)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func _goml_HashMap_Vec_isize_string_new() *_goml_map_7Vec_int_string {
    var t0 *_goml_map_7Vec_int_string = hashmap_new__7Vec_int_string()
    return t0
}

func _goml_HashMap_Vec_isize_string_set(self *_goml_map_7Vec_int_string, key *_goml_vec_int, value string) struct{} {
    hashmap_set__7Vec_int_string(self, key, value)
    return struct{}{}
}

func _goml_HashMap_Vec_isize_string_get(self *_goml_map_7Vec_int_string, key *_goml_vec_int) _goml_Option__string {
    var t0 _goml_Option__string = hashmap_get__7Vec_int_string(self, key)
    return t0
}

func _goml_Option_string_unwrap_or(self _goml_Option__string, fallback string) string {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 string = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Default_isize_string_default() _goml_Tuple2_int_string {
    var t0 int
    t0 = 0
    var t1 string
    t1 = ""
    var t2 _goml_Tuple2_int_string = _goml_Tuple2_int_string{
        _0: t0,
        _1: t1,
    }
    return t2
}

func _goml_Default_isize_3_default() [3]int {
    var t0 int
    t0 = 0
    var t1 int
    t1 = 0
    var t2 int
    t2 = 0
    var t3 [3]int = [3]int{t0, t1, t2}
    return t3
}

func std_cmp_PartialOrd_isize_isize_lt(self _goml_Tuple2_int_int, other _goml_Tuple2_int_int) bool {
    var t0 int = self._0
    var t1 int = other._0
    var t2 bool
    var t13 bool = t0 == t1
    t2 = t13
    if t2 {
        var t3 int = self._1
        var t4 int = other._1
        var t5 bool
        var t9 bool = t3 == t4
        t5 = t9
        if t5 {
            return false
        } else {
            var t6 int = self._1
            var t7 int = other._1
            var t8 bool = std_cmp_trait_default_PartialOrd_lt_Self_isize(t6, t7)
            return t8
        }
    } else {
        var t10 int = self._0
        var t11 int = other._0
        var t12 bool = std_cmp_trait_default_PartialOrd_lt_Self_isize(t10, t11)
        return t12
    }
}

func std_cmp_Ord_isize_2_cmp(self [2]int, other [2]int) _goml_Ordering {
    var t0 int = array_get__2_int(self, 0)
    var t1 int = array_get__2_int(other, 0)
    var _structural_ordering_ _goml_Ordering
    var t8 bool = t0 < t1
    if t8 {
        _structural_ordering_ = _goml_Less
    } else {
        var t9 bool = t0 > t1
        if t9 {
            _structural_ordering_ = _goml_Greater
        } else {
            _structural_ordering_ = _goml_Equal
        }
    }
    var t2 bool
    switch _structural_ordering_ {
    case _goml_Less:
        t2 = false
    case _goml_Equal:
        t2 = true
    case _goml_Greater:
        t2 = false
    default:
        panic("non-exhaustive match")
    }
    if t2 {
        var t3 int = array_get__2_int(self, 1)
        var t4 int = array_get__2_int(other, 1)
        var _structural_ordering_1 _goml_Ordering
        var t6 bool = t3 < t4
        if t6 {
            _structural_ordering_1 = _goml_Less
        } else {
            var t7 bool = t3 > t4
            if t7 {
                _structural_ordering_1 = _goml_Greater
            } else {
                _structural_ordering_1 = _goml_Equal
            }
        }
        var t5 bool
        switch _structural_ordering_1 {
        case _goml_Less:
            t5 = false
        case _goml_Equal:
            t5 = true
        case _goml_Greater:
            t5 = false
        default:
            panic("non-exhaustive match")
        }
        if t5 {
            return _goml_Equal
        } else {
            return _structural_ordering_1
        }
    } else {
        return _structural_ordering_
    }
}

func std_cmp_PartialOrd_f64_f64_partial_cmp(self _goml_Tuple2_float64_float64, other _goml_Tuple2_float64_float64) _goml_Option__Ordering {
    var t0 float64 = self._0
    var t1 float64 = other._0
    var _structural_partial_ordering_ _goml_Option__Ordering
    var t2 _goml_Ordering
    var t15 bool = t0 < t1
    if t15 {
        var t16 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: _goml_Less,
            _tag: 1,
        }
        _structural_partial_ordering_ = t16
        t2 = _goml_Less
    } else {
        var t17 bool = t0 > t1
        if t17 {
            var t18 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Greater,
                _tag: 1,
            }
            _structural_partial_ordering_ = t18
            t2 = _goml_Greater
        } else {
            var t19 bool = t0 == t1
            if t19 {
                var t20 _goml_Option__Ordering = _goml_Option__Ordering{
                    _p0: _goml_Equal,
                    _tag: 1,
                }
                _structural_partial_ordering_ = t20
                t2 = _goml_Equal
            } else {
                return _goml_Option__Ordering{
                    _tag: 0,
                }
            }
        }
    }
    var t3 bool
    switch t2 {
    case _goml_Less:
        t3 = false
    case _goml_Equal:
        t3 = true
    case _goml_Greater:
        t3 = false
    default:
        panic("non-exhaustive match")
    }
    if t3 {
        var t4 float64 = self._1
        var t5 float64 = other._1
        var _structural_partial_ordering_1 _goml_Option__Ordering
        var t6 _goml_Ordering
        var t9 bool = t4 < t5
        if t9 {
            var t10 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Less,
                _tag: 1,
            }
            _structural_partial_ordering_1 = t10
            t6 = _goml_Less
        } else {
            var t11 bool = t4 > t5
            if t11 {
                var t12 _goml_Option__Ordering = _goml_Option__Ordering{
                    _p0: _goml_Greater,
                    _tag: 1,
                }
                _structural_partial_ordering_1 = t12
                t6 = _goml_Greater
            } else {
                var t13 bool = t4 == t5
                if t13 {
                    var t14 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    _structural_partial_ordering_1 = t14
                    t6 = _goml_Equal
                } else {
                    return _goml_Option__Ordering{
                        _tag: 0,
                    }
                }
            }
        }
        var t7 bool
        switch t6 {
        case _goml_Less:
            t7 = false
        case _goml_Equal:
            t7 = true
        case _goml_Greater:
            t7 = false
        default:
            panic("non-exhaustive match")
        }
        if t7 {
            var t8 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Equal,
                _tag: 1,
            }
            return t8
        } else {
            return _structural_partial_ordering_1
        }
    } else {
        return _structural_partial_ordering_
    }
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_Option_Ordering_is_some(self _goml_Option__Ordering) bool {
    switch self._tag {
    case 0:
        return false
    case 1:
        return true
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_PartialOrd_GenericPair_isize_partial_cmp(self _goml_GenericPair__isize, other _goml_GenericPair__isize) _goml_Option__Ordering {
    var t0 int = self.first
    var t1 int = other.first
    var t2 _goml_Ordering
    var t17 bool = t0 < t1
    var t18 _goml_Ordering
    if t17 {
        t18 = _goml_Less
    } else {
        var t19 bool = t0 > t1
        if t19 {
            t18 = _goml_Greater
        } else {
            t18 = _goml_Equal
        }
    }
    t2 = t18
    switch t2 {
    case _goml_Equal:
        var t3 int = self.second
        var t4 int = other.second
        var t5 _goml_Ordering
        var t13 bool = t3 < t4
        var t14 _goml_Ordering
        if t13 {
            t14 = _goml_Less
        } else {
            var t15 bool = t3 > t4
            if t15 {
                t14 = _goml_Greater
            } else {
                t14 = _goml_Equal
            }
        }
        t5 = t14
        switch t5 {
        case _goml_Equal:
            var t6 *_goml_vec_int = self.nested
            var t7 *_goml_vec_int = other.nested
            var t8 _goml_Option__Ordering = std_cmp_PartialOrd_Vec_isize_partial_cmp(t6, t7)
            switch t8._tag {
            case 0:
                return _goml_Option__Ordering{
                    _tag: 0,
                }
            case 1:
                var t9 _goml_Ordering = t8._p0
                switch t9 {
                case _goml_Equal:
                    var t10 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t10
                default:
                    var t11 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: t9,
                        _tag: 1,
                    }
                    return t11
                }
            default:
                panic("non-exhaustive match")
            }
        default:
            var t12 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: t5,
                _tag: 1,
            }
            return t12
        }
    default:
        var t16 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: t2,
            _tag: 1,
        }
        return t16
    }
}

func std_cmp_PartialOrd_Phantom_NoTraits_partial_cmp(self _goml_Phantom__NoTraits, other _goml_Phantom__NoTraits) _goml_Option__Ordering {
    var t0 int
    switch self {
    case _goml_First:
        t0 = 0
    case _goml_Second:
        t0 = 1
    default:
        panic("non-exhaustive match")
    }
    var t1 int
    switch other {
    case _goml_First:
        t1 = 0
    case _goml_Second:
        t1 = 1
    default:
        panic("non-exhaustive match")
    }
    var t2 bool = t0 < t1
    if t2 {
        var t3 _goml_Option__Ordering = _goml_Option__Ordering{
            _p0: _goml_Less,
            _tag: 1,
        }
        return t3
    } else {
        var t4 bool = t0 > t1
        if t4 {
            var t5 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Greater,
                _tag: 1,
            }
            return t5
        } else {
            switch other {
            case _goml_First:
                switch self {
                case _goml_First:
                    var t6 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t6
                default:
                    var t7 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t7
                }
            case _goml_Second:
                switch self {
                case _goml_Second:
                    var t8 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t8
                default:
                    var t9 _goml_Option__Ordering = _goml_Option__Ordering{
                        _p0: _goml_Equal,
                        _tag: 1,
                    }
                    return t9
                }
            default:
                panic("non-exhaustive match")
            }
        }
    }
}

func std_cmp_PartialOrd_Vec_isize_partial_cmp(self *_goml_vec_int, other *_goml_vec_int) _goml_Option__Ordering {
    var t0 int
    var t25 int = vec_len__int(self)
    t0 = t25
    var t1 int
    var t24 int = vec_len__int(other)
    t1 = t24
    var t2 bool = t0 < t1
    var t3 int
    if t2 {
        var t22 int = vec_len__int(self)
        t3 = t22
    } else {
        var t23 int = vec_len__int(other)
        t3 = t23
    }
    var index int = 0
    Loop_loop0:
    for {
        var t12 bool = index < t3
        if t12 {
            var t13 int = vec_get__int(self, index)
            var t14 int = vec_get__int(other, index)
            var t15 _goml_Ordering
            var t19 bool = t13 < t14
            var t20 _goml_Ordering
            if t19 {
                t20 = _goml_Less
            } else {
                var t21 bool = t13 > t14
                if t21 {
                    t20 = _goml_Greater
                } else {
                    t20 = _goml_Equal
                }
            }
            t15 = t20
            switch t15 {
            case _goml_Equal:
                var compound_old int = index
                var compound_value int = 1
                var t16 int = compound_old + compound_value
                index = t16
                continue
            default:
                var t18 _goml_Option__Ordering = _goml_Option__Ordering{
                    _p0: t15,
                    _tag: 1,
                }
                return t18
            }
        } else {
            break Loop_loop0
        }
    }
    var t4 int
    var t11 int = vec_len__int(self)
    t4 = t11
    var t5 int
    var t10 int = vec_len__int(other)
    t5 = t10
    var t6 bool = t4 < t5
    var t7 _goml_Ordering
    if t6 {
        t7 = _goml_Less
    } else {
        var t9 bool = t4 > t5
        if t9 {
            t7 = _goml_Greater
        } else {
            t7 = _goml_Equal
        }
    }
    var t8 _goml_Option__Ordering = _goml_Option__Ordering{
        _p0: t7,
        _tag: 1,
    }
    return t8
}

func std_cmp_PartialOrd_Option_isize_partial_cmp(self _goml_Option__isize, other _goml_Option__isize) _goml_Option__Ordering {
    switch other._tag {
    case 0:
        switch self._tag {
        case 0:
            var t0 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Equal,
                _tag: 1,
            }
            return t0
        case 1:
            var t1 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Greater,
                _tag: 1,
            }
            return t1
        default:
            panic("non-exhaustive match")
        }
    case 1:
        var t2 int = other._p0
        switch self._tag {
        case 0:
            var t3 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Less,
                _tag: 1,
            }
            return t3
        case 1:
            var t4 int = self._p0
            var t5 bool = t4 < t2
            var t6 _goml_Ordering
            if t5 {
                t6 = _goml_Less
            } else {
                var t8 bool = t4 > t2
                if t8 {
                    t6 = _goml_Greater
                } else {
                    t6 = _goml_Equal
                }
            }
            var t7 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: t6,
                _tag: 1,
            }
            return t7
        default:
            panic("non-exhaustive match")
        }
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_PartialOrd_Result_isize_string_partial_cmp(self _goml_Result__isize__string, other _goml_Result__isize__string) _goml_Option__Ordering {
    switch other._tag {
    case 0:
        var t0 int = other._p0
        switch self._tag {
        case 0:
            var t1 int = self._p0
            var t2 bool = t1 < t0
            var t3 _goml_Ordering
            if t2 {
                t3 = _goml_Less
            } else {
                var t5 bool = t1 > t0
                if t5 {
                    t3 = _goml_Greater
                } else {
                    t3 = _goml_Equal
                }
            }
            var t4 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: t3,
                _tag: 1,
            }
            return t4
        case 1:
            var t6 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Greater,
                _tag: 1,
            }
            return t6
        default:
            panic("non-exhaustive match")
        }
    case 1:
        var t7 string = other._p1
        switch self._tag {
        case 0:
            var t8 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: _goml_Less,
                _tag: 1,
            }
            return t8
        case 1:
            var t9 string = self._p1
            var t10 bool = t9 < t7
            var t11 _goml_Ordering
            if t10 {
                t11 = _goml_Less
            } else {
                var t13 bool = t9 > t7
                if t13 {
                    t11 = _goml_Greater
                } else {
                    t11 = _goml_Equal
                }
            }
            var t12 _goml_Option__Ordering = _goml_Option__Ordering{
                _p0: t11,
                _tag: 1,
            }
            return t12
        default:
            panic("non-exhaustive match")
        }
    default:
        panic("non-exhaustive match")
    }
}

func std_cmp_PartialOrd_Slice_isize_partial_cmp(self []int, other []int) _goml_Option__Ordering {
    var t0 int
    var t25 int = len(self)
    t0 = t25
    var t1 int
    var t24 int = len(other)
    t1 = t24
    var t2 bool = t0 < t1
    var t3 int
    if t2 {
        var t22 int = len(self)
        t3 = t22
    } else {
        var t23 int = len(other)
        t3 = t23
    }
    var index int = 0
    Loop_loop0:
    for {
        var t12 bool = index < t3
        if t12 {
            var t13 int = self[index]
            var t14 int = other[index]
            var t15 _goml_Ordering
            var t19 bool = t13 < t14
            var t20 _goml_Ordering
            if t19 {
                t20 = _goml_Less
            } else {
                var t21 bool = t13 > t14
                if t21 {
                    t20 = _goml_Greater
                } else {
                    t20 = _goml_Equal
                }
            }
            t15 = t20
            switch t15 {
            case _goml_Equal:
                var compound_old int = index
                var compound_value int = 1
                var t16 int = compound_old + compound_value
                index = t16
                continue
            default:
                var t18 _goml_Option__Ordering = _goml_Option__Ordering{
                    _p0: t15,
                    _tag: 1,
                }
                return t18
            }
        } else {
            break Loop_loop0
        }
    }
    var t4 int
    var t11 int = len(self)
    t4 = t11
    var t5 int
    var t10 int = len(other)
    t5 = t10
    var t6 bool = t4 < t5
    var t7 _goml_Ordering
    if t6 {
        t7 = _goml_Less
    } else {
        var t9 bool = t4 > t5
        if t9 {
            t7 = _goml_Greater
        } else {
            t7 = _goml_Equal
        }
    }
    var t8 _goml_Option__Ordering = _goml_Option__Ordering{
        _p0: t7,
        _tag: 1,
    }
    return t8
}

func std_cmp_trait_default_PartialOrd_lt_Self_isize(self int, other int) bool {
    var t0 _goml_Ordering
    var t1 bool = self < other
    var t2 _goml_Ordering
    if t1 {
        t2 = _goml_Less
    } else {
        var t3 bool = self > other
        if t3 {
            t2 = _goml_Greater
        } else {
            t2 = _goml_Equal
        }
    }
    t0 = t2
    switch t0 {
    case _goml_Less:
        return true
    case _goml_Equal:
        return false
    case _goml_Greater:
        return false
    default:
        panic("non-exhaustive match")
    }
}

func _goml_PartialEq_Vec_isize_eq(self *_goml_vec_int, other *_goml_vec_int) bool {
    var t0 int
    var t13 int = vec_len__int(self)
    t0 = t13
    var t1 int
    var t12 int = vec_len__int(other)
    t1 = t12
    var t2 bool = t0 != t1
    if t2 {
        return false
    } else {
        var index int = 0
        Loop_loop0:
        for {
            var t3 int
            var t11 int = vec_len__int(self)
            t3 = t11
            var t4 bool = index < t3
            if t4 {
                var t5 int = vec_get__int(self, index)
                var t6 int = vec_get__int(other, index)
                var t7 bool
                var t10 bool = t5 == t6
                t7 = t10
                if t7 {
                    var compound_old int = index
                    var compound_value int = 1
                    var t8 int = compound_old + compound_value
                    index = t8
                    continue
                } else {
                    return false
                }
            } else {
                break Loop_loop0
            }
        }
        return true
    }
}

func _goml_Hash_Vec_isize_hash(self *_goml_vec_int) uint64 {
    var value uint64 = 14695981039346656037
    var index int = 0
    Loop_loop0:
    for {
        var t0 int
        var t9 int = vec_len__int(self)
        t0 = t9
        var t1 bool = index < t0
        if t1 {
            var t2 uint64 = value * 1099511628211
            var t3 int = vec_get__int(self, index)
            var t4 uint64
            var t8 uint64 = _goml_runtime_core_int_hash(t3)
            t4 = t8
            var t5 uint64 = t2 + t4
            value = t5
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    return value
}

func _goml_PartialEq_isize_string_eq(self _goml_Tuple2_int_string, other _goml_Tuple2_int_string) bool {
    var t0 int = self._0
    var t1 int = other._0
    var t2 bool
    var t7 bool = t0 == t1
    t2 = t7
    if t2 {
        var t3 string = self._1
        var t4 string = other._1
        var t5 bool
        var t6 bool = t3 == t4
        t5 = t6
        if t5 {
            return true
        } else {
            return false
        }
    } else {
        return false
    }
}

func _goml_Hash_isize_string_hash(self _goml_Tuple2_int_string) uint64 {
    var _structural_hash_ uint64 = 14695981039346656037
    var t0 uint64 = _structural_hash_ * 1099511628211
    var t1 int = self._0
    var t2 uint64
    var t7 uint64 = _goml_runtime_core_int_hash(t1)
    t2 = t7
    var _structural_hash_1 uint64 = t0 + t2
    var t3 uint64 = _structural_hash_1 * 1099511628211
    var t4 string = self._1
    var t5 uint64
    var t6 uint64 = _goml_runtime_core_string_hash(t4)
    t5 = t6
    var _structural_hash_2 uint64 = t3 + t5
    return _structural_hash_2
}

func _goml_PartialEq_isize_2_eq(self [2]int, other [2]int) bool {
    var t0 int = array_get__2_int(self, 0)
    var t1 int = array_get__2_int(other, 0)
    var t2 bool
    var t7 bool = t0 == t1
    t2 = t7
    if t2 {
        var t3 int = array_get__2_int(self, 1)
        var t4 int = array_get__2_int(other, 1)
        var t5 bool
        var t6 bool = t3 == t4
        t5 = t6
        if t5 {
            return true
        } else {
            return false
        }
    } else {
        return false
    }
}

func _goml_Hash_isize_2_hash(self [2]int) uint64 {
    var _structural_hash_ uint64 = 14695981039346656037
    var t0 uint64 = _structural_hash_ * 1099511628211
    var t1 int = array_get__2_int(self, 0)
    var t2 uint64
    var t7 uint64 = _goml_runtime_core_int_hash(t1)
    t2 = t7
    var _structural_hash_1 uint64 = t0 + t2
    var t3 uint64 = _structural_hash_1 * 1099511628211
    var t4 int = array_get__2_int(self, 1)
    var t5 uint64
    var t6 uint64 = _goml_runtime_core_int_hash(t4)
    t5 = t6
    var _structural_hash_2 uint64 = t3 + t5
    return _structural_hash_2
}

func main() {
    main0()
}
