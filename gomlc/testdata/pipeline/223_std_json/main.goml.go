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

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_get(s string, i int) rune {
    return rune(s[i])
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_byte_slice(s string, start int, end int) string {
    return s[start:end]
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_char_to_string(x rune) string {
    return string(x)
}

func _goml_runtime_core_char_from_uint32(value uint32) _goml_Tuple2_bool_char {
    return _goml_Tuple2_bool_char{
        _0: true,
        _1: rune(value),
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_Tuple2_string__pkg_std__json__Value struct {
    items []_goml_Tuple2_string__pkg_std__json__Value
}

func vec_new__Tuple2_string__pkg_std__json__Value() *_goml_vec_Tuple2_string__pkg_std__json__Value {
    return &_goml_vec_Tuple2_string__pkg_std__json__Value{
        items: nil,
    }
}

func vec_push__Tuple2_string__pkg_std__json__Value(vec *_goml_vec_Tuple2_string__pkg_std__json__Value, elem _goml_Tuple2_string__pkg_std__json__Value) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Tuple2_string__pkg_std__json__Value(vec *_goml_vec_Tuple2_string__pkg_std__json__Value, index int) _goml_Tuple2_string__pkg_std__json__Value {
    return vec.items[index]
}

func vec_len__Tuple2_string__pkg_std__json__Value(vec *_goml_vec_Tuple2_string__pkg_std__json__Value) int {
    return int(len(vec.items))
}

type _goml_vec_uint8 struct {
    items []uint8
}

func vec_new__uint8() *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: nil,
    }
}

func vec_with_capacity__uint8(capacity int) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: make([]uint8, 0, capacity),
    }
}

func vec_push__uint8(vec *_goml_vec_uint8, elem uint8) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__uint8(vec *_goml_vec_uint8, index int) uint8 {
    return vec.items[index]
}

func vec_len__uint8(vec *_goml_vec_uint8) int {
    return int(len(vec.items))
}

func vec_reserve__uint8(vec *_goml_vec_uint8, additional int) struct{} {
    if additional < 0 {
        panic("negative vector capacity")
    }
    var length int = len(vec.items)
    var required int = length + additional
    if required < length {
        panic("vector capacity overflow")
    }
    if required > cap(vec.items) {
        var next_capacity int = cap(vec.items) * 2
        if next_capacity < required {
            next_capacity = required
        }
        var next_items []uint8 = make([]uint8, length, next_capacity)
        copy(next_items, vec.items)
        vec.items = next_items
    }
    return struct{}{}
}

type _goml_vec__pkg_std__json__Value struct {
    items []_pkg_std__json__Value
}

func vec_new___pkg_std__json__Value() *_goml_vec__pkg_std__json__Value {
    return &_goml_vec__pkg_std__json__Value{
        items: nil,
    }
}

func vec_push___pkg_std__json__Value(vec *_goml_vec__pkg_std__json__Value, elem _pkg_std__json__Value) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get___pkg_std__json__Value(vec *_goml_vec__pkg_std__json__Value, index int) _pkg_std__json__Value {
    return vec.items[index]
}

func vec_len___pkg_std__json__Value(vec *_goml_vec__pkg_std__json__Value) int {
    return int(len(vec.items))
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_vec_int struct {
    items []int
}

type _goml_vec_Tuple2_string__pkg_std__serde__Schema struct {
    items []_goml_Tuple2_string__pkg_std__serde__Schema
}

type _goml_vec__pkg_std__serde__ValueDeserializeFrame struct {
    items []_pkg_std__serde__ValueDeserializeFrame
}

type _goml_vec_Tuple2_string__pkg_std__serde__Value struct {
    items []_goml_Tuple2_string__pkg_std__serde__Value
}

type _goml_vec__pkg_std__serde__ValueSerializeFrame struct {
    items []_pkg_std__serde__ValueSerializeFrame
}

type _goml_vec__pkg_std__text__LineIndexWideChar struct {
    items []_pkg_std__text__LineIndexWideChar
}

type _goml_vec__pkg_std__text__LineIndexCheckpoint struct {
    items []_pkg_std__text__LineIndexCheckpoint
}

type _goml_vec__pkg_std__text__ReplacementNode struct {
    items []_pkg_std__text__ReplacementNode
}

type _goml_vec_string struct {
    items []string
}

type _goml_vec__pkg_std__json__JsonDeserializeFrame struct {
    items []_pkg_std__json__JsonDeserializeFrame
}

type _goml_vec__pkg_std__json__JsonSerializeFrame struct {
    items []_pkg_std__json__JsonSerializeFrame
}

type _goml_vec__pkg_std__json__PathSegment struct {
    items []_pkg_std__json__PathSegment
}

type _goml_vec__pkg_std__json__TokenFrame struct {
    items []_pkg_std__json__TokenFrame
}

type _goml_vec_Tuple2_22_pkg_std__serde__Value__pkg_std__serde__Value struct {
    items []_goml_Tuple2_22_pkg_std__serde__Value__pkg_std__serde__Value
}

type _goml_vec__pkg_std__serde__Value struct {
    items []_pkg_std__serde__Value
}

type _goml_vec__pkg_std__serde__Schema struct {
    items []_pkg_std__serde__Schema
}

type _goml_vec__pkg_std__serde__VariantSchema struct {
    items []_pkg_std__serde__VariantSchema
}

type _goml_ref_int struct {
    value int
}

func ref__int(value int) *_goml_ref_int {
    return &_goml_ref_int{
        value: value,
    }
}

func ref_get__int(reference *_goml_ref_int) int {
    return reference.value
}

func ref_set__int(reference *_goml_ref_int, value int) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref__pkg_Option___std__utf8__Utf8Error struct {
    value _pkg_Option___std__utf8__Utf8Error
}

type _goml_ref_bool struct {
    value bool
}

type _goml_ref_string struct {
    value string
}

type _goml_ref_Option__isize struct {
    value _goml_Option__isize
}

type _goml_ref__pkg_Option___std__serde__Value struct {
    value _pkg_Option___std__serde__Value
}

type _goml_ref__pkg_Option___std__json__FailureDescriptor struct {
    value _pkg_Option___std__json__FailureDescriptor
}

type _goml_ref__pkg_std__json__StreamDeserializeState struct {
    value _pkg_std__json__StreamDeserializeState
}

type _goml_ref__pkg_std__json__StreamSerializeState struct {
    value _pkg_std__json__StreamSerializeState
}

type _goml_ref_Option__string struct {
    value _goml_Option__string
}

type _goml_entry_uint8_int struct {
    active bool
    key uint8
    value int
}

type _goml_map_uint8_int struct {
    indices map[uint8]int
    entries []_goml_entry_uint8_int
    membershipVersion uint64
    len int
}

type _goml_Tuple2_string__pkg_std__json__Value struct {
    _0 string
    _1 _pkg_std__json__Value
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_Tuple3_bool_char_int struct {
    _0 bool
    _1 rune
    _2 int
}

type _goml_Tuple2_bool_char struct {
    _0 bool
    _1 rune
}

type _goml_Tuple2_string__pkg_std__serde__Schema struct {
    _0 string
    _1 _pkg_std__serde__Schema
}

type _goml_Tuple2_string__pkg_std__serde__Value struct {
    _0 string
    _1 _pkg_std__serde__Value
}

type _goml_Tuple2_22_pkg_std__serde__Value__pkg_std__serde__Value struct {
    _0 _pkg_std__serde__Value
    _1 _pkg_std__serde__Value
}

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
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

type _pkg_std__unicode__Range struct {
    low uint32
    high uint32
    stride uint32
}

type _pkg_std__unicode__RangeTable struct {
    data string
}

type _pkg_std__unicode__CaseMapping struct {
    from rune
    upper rune
    lower rune
    title rune
}

type _pkg_std__unicode__SpecialCase struct {
    data string
}

type _pkg_std__bytes__BoundsError struct {
    offset_value int
    needed_value int
    length_value int
}

type _pkg_std__bytes__Builder struct {
    values *_goml_vec_uint8
}

type _pkg_std__bytes__Bytes struct {
    values *_goml_vec_uint8
}

type _pkg_std__bytes__FrozenBytes struct {
    values _goml_FrozenVec__u8
    offset int
    length int
}

type _pkg_std__bytes__Finder struct {
    pattern *_goml_vec_uint8
    fallback *_goml_vec_int
}

type _pkg_std__utf8__Utf8Error struct {
    valid_up_to_value int
    error_length_value _goml_Option__isize
}

type _pkg_std__utf8__Decoder struct {
    pending *_goml_vec_uint8
    offset *_goml_ref_int
    failure *_goml_ref__pkg_Option___std__utf8__Utf8Error
    finished *_goml_ref_bool
}

type _pkg_std__io__ErrorDetails struct {
    kind_value _pkg_std__io__ErrorKind
    operation_value string
    context_value _goml_Option__string
    raw_os_code_value _goml_Option__isize
    message_value string
}

type _pkg_std__io__Error struct {
    details _pkg_std__io__ErrorDetails
}

type _pkg_std__io__TransferError struct {
    transferred_value uint
    error_value _pkg_std__io__Error
}

type _pkg_std__io__Cursor struct {
    data _pkg_std__bytes__Bytes
    offset *_goml_ref_int
    limit int
}

type _pkg_std__io__Discard struct {}

type _pkg_std__io__PeekError struct {
    available_value []uint8
    error_value _pkg_std__io__Error
}

type _pkg_std__io__Stdout struct {}

type _pkg_std__io__Stderr struct {}

type _pkg_std__io__Stdin struct {}

type _pkg_std__io__StringReader struct {
    value *_goml_ref_string
    offset *_goml_ref_int
    previous_char *_goml_ref_Option__isize
}

type _pkg_std__io__CopyError struct {
    read_value uint64
    written_value uint64
    cause _pkg_std__io__Error
}

type _pkg_std__io__ReadFragment struct {
    bytes_value []uint8
    end_value _pkg_std__io__FragmentEnd
    consumed_value int
}

type _pkg_std__io__FragmentError struct {
    bytes_value []uint8
    error_value _pkg_std__io__Error
}

type _pkg_std__io__PipePacket struct {
    input []uint8
    consumed int
    reply chan _pkg_Result___isize___std__io__TransferError
}

type _pkg_std__io__PipeState struct {
    read_closed _pkg_Option___std__io__Error
    write_closed _pkg_Option___Option___std__io__Error
    active _pkg_Option___std__io__PipePacket
    changed chan struct{}
}

type _pkg_std__io__PipeReader struct {
    state chan _pkg_std__io__PipeState
}

type _pkg_std__io__PipeWriter struct {
    state chan _pkg_std__io__PipeState
}

type _pkg_std__num__ParseBoolError struct {
    input_value string
}

type _pkg_std__num__ParseIntError struct {
    details _pkg_std__io__ErrorDetails
    input_value string
    radix_value int
}

type _pkg_std__num__ParseFloatError struct {
    details _pkg_std__io__ErrorDetails
    input_value string
    range_value bool
}

type _pkg_std__num__IntegerDigits struct {
    bytes [65]uint8
    start int
}

type _pkg_std__serde__VariantSchema struct {
    index int
    name string
    kind int
    fields *_goml_vec_Tuple2_string__pkg_std__serde__Schema
}

type _pkg_std__serde__ValueDeserializer struct {
    current *_goml_ref__pkg_Option___std__serde__Value
    frames *_goml_vec__pkg_std__serde__ValueDeserializeFrame
    track_unused bool
    unused_fields *_goml_vec_Tuple2_string__pkg_std__serde__Value
}

type _pkg_std__serde__ValueSerializer struct {
    frames *_goml_vec__pkg_std__serde__ValueSerializeFrame
    result *_goml_ref__pkg_Option___std__serde__Value
}

type _pkg_std__text__LineColumn struct {
    line int
    column int
}

type _pkg_std__text__LineIndexWideChar struct {
    start int
    end int
}

type _pkg_std__text__LineIndexCheckpoint struct {
    utf16_adjustment int
    utf32_adjustment int
}

type _pkg_std__text__LineIndex struct {
    line_starts *_goml_vec_int
    line_ends *_goml_vec_int
    wide_offsets *_goml_vec_int
    wide_chars *_goml_vec__pkg_std__text__LineIndexWideChar
    checkpoints *_goml_vec__pkg_std__text__LineIndexCheckpoint
    source_length int
}

type _pkg_std__text__StringBuilder struct {
    values *_goml_vec_uint8
}

type _pkg_std__text__Finder struct {
    pattern string
    fallback *_goml_vec_int
}

type _pkg_std__text__ReplacementNode struct {
    edges *_goml_map_uint8_int
    rule int
    first_rule int
}

type _pkg_std__text__Replacer struct {
    nodes *_goml_vec__pkg_std__text__ReplacementNode
    replacements *_goml_vec_string
}

type _pkg_std__text__ReplacementCursor struct {
    replacer _pkg_std__text__Replacer
    value string
    max_bytes int
    max_work int
    work *_goml_ref_int
    used *_goml_ref_int
    offset *_goml_ref_int
    ignore_empty *_goml_ref_bool
}

type _pkg_std__json__JsonDeserializer struct {
    parser _pkg_std__json__JsonParser
    frames *_goml_vec__pkg_std__json__JsonDeserializeFrame
}

type _pkg_std__json__JsonParser struct {
    input string
    index *_goml_ref_int
}

type _pkg_std__json__JsonSerializer struct {
    builder _pkg_std__text__StringBuilder
    frames *_goml_vec__pkg_std__json__JsonSerializeFrame
    root_written *_goml_ref_bool
}

type _pkg_std__json__DecodeLimits struct {
    max_input_bytes int
    max_value_bytes int
    max_depth int
    max_values int
    max_string_bytes int
    max_number_bytes int
    max_container_entries int
    max_path_bytes int
    max_serde_frames int
    max_events int
}

type _pkg_std__json__EncodeLimits struct {
    max_output_bytes int
    max_depth int
    max_values int
    max_string_bytes int
    max_number_bytes int
    max_container_entries int
    max_path_bytes int
    max_serde_frames int
    max_events int
}

type _pkg_std__json__Error struct {
    kind_value _pkg_std__json__ErrorKind
    offset_value int
    path_value *_goml_vec__pkg_std__json__PathSegment
    message_value string
    cause_value _pkg_Option___std__io__Error
    read_value uint
    written_value uint
}

type _pkg_std__json__TokenRecord struct {
    token _pkg_std__json__Token
    start_offset int
    path *_goml_vec__pkg_std__json__PathSegment
}

type _pkg_std__json__FailureDescriptor struct {
    kind _pkg_std__json__ErrorKind
    offset int
    path *_goml_vec__pkg_std__json__PathSegment
    message string
    cause _pkg_Option___std__io__Error
}

type _pkg_std__json__StreamSession struct {
    first_error *_goml_ref__pkg_Option___std__json__FailureDescriptor
    active *_goml_ref_bool
    generation *_goml_ref_int
    events *_goml_ref_int
    offset *_goml_ref_int
    read *_goml_ref_int
    written *_goml_ref_int
    path *_goml_vec__pkg_std__json__PathSegment
    path_bytes *_goml_ref_int
    direction _pkg_std__json__StreamDirection
}

type _pkg_std__json__StreamLease struct {
    session _pkg_std__json__StreamSession
    generation int
    max_events int
}

type _pkg_std__json__TokenFrame struct {
    kind _pkg_std__json__TokenContainer
    phase *_goml_ref_int
    entries *_goml_ref_int
    child_path *_goml_ref_bool
}

type _pkg_std__json__TokenState struct {
    frames *_goml_vec__pkg_std__json__TokenFrame
    root_started *_goml_ref_bool
    root_complete *_goml_ref_bool
    need_root_separator *_goml_ref_bool
    values *_goml_ref_int
}

type _pkg_std__json__StreamTokenRecord struct {
    record _pkg_std__json__TokenRecord
    skipped bool
}

type _pkg_std__json__StreamDeserializeFrame struct {
    kind _pkg_std__json__StreamDeserializeKind
    state *_goml_ref__pkg_std__json__StreamDeserializeState
    index *_goml_ref_int
    length *_goml_ref_int
    done *_goml_ref_bool
    tagged bool
    variant_kind *_goml_ref_int
}

type _pkg_std__json__StreamSerializeFrame struct {
    kind _pkg_std__json__StreamSerializeKind
    length int
    index *_goml_ref_int
    state *_goml_ref__pkg_std__json__StreamSerializeState
    child_path *_goml_ref_bool
    variant_path bool
    depth int
}

type closure_env_std_json_parse_json_value_0 struct {}

type _goml_FrozenVec__u8 struct {
    values *_goml_vec_uint8
}

type _goml_Ordering uint8

type _pkg_std__unicode__TableError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__unicode__Case uint8

type _pkg_std__bytes__TransformError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__utf8__Prefix struct {
    _p1 int
    _p0 rune
    _tag uint8
}

type _pkg_std__utf8__DecoderError interface {
    is_pkg_std__utf8__DecoderError()
}

type _pkg_std__utf8__DecoderError_InvalidUtf8 struct {
    _0 _pkg_std__utf8__Utf8Error
}

func (_ _pkg_std__utf8__DecoderError_InvalidUtf8) is_pkg_std__utf8__DecoderError() {}

type _goml_Finished struct {}

func (_ _goml_Finished) is_pkg_std__utf8__DecoderError() {}

type _goml_OffsetOverflow struct {}

func (_ _goml_OffsetOverflow) is_pkg_std__utf8__DecoderError() {}

type _pkg_std__io__ErrorKind uint8

type _pkg_std__io__ScanStep interface {
    is_pkg_std__io__ScanStep()
}

type _goml_More struct {
    _0 int
}

func (_ _goml_More) is_pkg_std__io__ScanStep() {}

type _goml_Token struct {
    _0 int
    _1 int
    _2 int
}

func (_ _goml_Token) is_pkg_std__io__ScanStep() {}

type _goml_Emit struct {
    _0 int
    _1 _pkg_std__bytes__Bytes
}

func (_ _goml_Emit) is_pkg_std__io__ScanStep() {}

type _goml_Final struct {
    _0 _goml_Option__tuple_isize_and_isize
}

func (_ _goml_Final) is_pkg_std__io__ScanStep() {}

type _pkg_std__io__SeekFrom struct {
    _p0 int
    _tag uint8
}

type _pkg_std__io__FragmentEnd uint8

type _pkg_std__math__bits__DivisionError uint8

type _pkg_std__num__FormatIntError struct {
    _p0 int
    _p1 int
    _tag uint8
}

type _pkg_std__num__IntWidthError interface {
    is_pkg_std__num__IntWidthError()
}

type _goml_InvalidWidth struct {
    _0 int
}

func (_ _goml_InvalidWidth) is_pkg_std__num__IntWidthError() {}

type _goml_Parse struct {
    _0 _pkg_std__num__ParseIntError
}

func (_ _goml_Parse) is_pkg_std__num__IntWidthError() {}

type _pkg_std__num__IntWidthError_OutOfRange struct {
    _0 int
}

func (_ _pkg_std__num__IntWidthError_OutOfRange) is_pkg_std__num__IntWidthError() {}

type _pkg_std__num__Rounding uint8

type _pkg_std__num__FloatConversionError uint8

type _pkg_std__num__FloatNotation uint8

type _pkg_std__num__PowerFormat struct {
    _p0 int
    _p1 bool
    _tag uint8
}

type _pkg_std__num__FormatFloatError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__num__DecimalStyle struct {
    _p0 bool
    _tag uint8
}

type _pkg_std__num__ParseComplexError uint8

type _pkg_std__num__ComplexFormat struct {
    _p1 int
    _p0 _pkg_std__num__FloatNotation
    _p2 bool
    _tag uint8
}

type _pkg_std__serde__FieldKey interface {
    is_pkg_std__serde__FieldKey()
}

type _goml_Position struct {
    _0 int
}

func (_ _goml_Position) is_pkg_std__serde__FieldKey() {}

type _pkg_std__serde__FieldKey_Name struct {
    _0 string
}

func (_ _pkg_std__serde__FieldKey_Name) is_pkg_std__serde__FieldKey() {}

type _pkg_std__serde__VariantKey interface {
    is_pkg_std__serde__VariantKey()
}

type _pkg_std__serde__VariantKey_Index struct {
    _0 int
}

func (_ _pkg_std__serde__VariantKey_Index) is_pkg_std__serde__VariantKey() {}

type _pkg_std__serde__VariantKey_Name struct {
    _0 string
}

func (_ _pkg_std__serde__VariantKey_Name) is_pkg_std__serde__VariantKey() {}

type _pkg_std__serde__Value interface {
    is_pkg_std__serde__Value()
}

type _pkg_std__serde__Value_Unit struct {}

func (_ _pkg_std__serde__Value_Unit) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Bool struct {
    _0 bool
}

func (_ _pkg_std__serde__Value_Bool) is_pkg_std__serde__Value() {}

type _goml_Int struct {
    _0 int
}

func (_ _goml_Int) is_pkg_std__serde__Value() {}

type _goml_Int8 struct {
    _0 int8
}

func (_ _goml_Int8) is_pkg_std__serde__Value() {}

type _goml_Int16 struct {
    _0 int16
}

func (_ _goml_Int16) is_pkg_std__serde__Value() {}

type _goml_Int32 struct {
    _0 int32
}

func (_ _goml_Int32) is_pkg_std__serde__Value() {}

type _goml_Int64 struct {
    _0 int64
}

func (_ _goml_Int64) is_pkg_std__serde__Value() {}

type _goml_Uint struct {
    _0 uint
}

func (_ _goml_Uint) is_pkg_std__serde__Value() {}

type _goml_Uint8 struct {
    _0 uint8
}

func (_ _goml_Uint8) is_pkg_std__serde__Value() {}

type _goml_Uint16 struct {
    _0 uint16
}

func (_ _goml_Uint16) is_pkg_std__serde__Value() {}

type _goml_Uint32 struct {
    _0 uint32
}

func (_ _goml_Uint32) is_pkg_std__serde__Value() {}

type _goml_Uint64 struct {
    _0 uint64
}

func (_ _goml_Uint64) is_pkg_std__serde__Value() {}

type _goml_Float32 struct {
    _0 float32
}

func (_ _goml_Float32) is_pkg_std__serde__Value() {}

type _goml_Float64 struct {
    _0 float64
}

func (_ _goml_Float64) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Number struct {
    _0 string
}

func (_ _pkg_std__serde__Value_Number) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_String struct {
    _0 string
}

func (_ _pkg_std__serde__Value_String) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Char struct {
    _0 rune
}

func (_ _pkg_std__serde__Value_Char) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Binary struct {
    _0 *_goml_vec_uint8
}

func (_ _pkg_std__serde__Value_Binary) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Map struct {
    _0 *_goml_vec_Tuple2_22_pkg_std__serde__Value__pkg_std__serde__Value
}

func (_ _pkg_std__serde__Value_Map) is_pkg_std__serde__Value() {}

type _goml_Extension struct {
    _0 int8
    _1 *_goml_vec_uint8
}

func (_ _goml_Extension) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Sequence struct {
    _0 *_goml_vec__pkg_std__serde__Value
}

func (_ _pkg_std__serde__Value_Sequence) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Tuple struct {
    _0 *_goml_vec__pkg_std__serde__Value
}

func (_ _pkg_std__serde__Value_Tuple) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Optional struct {
    _0 *_goml_vec__pkg_std__serde__Value
}

func (_ _pkg_std__serde__Value_Optional) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Struct struct {
    _0 *_goml_vec_Tuple2_string__pkg_std__serde__Value
}

func (_ _pkg_std__serde__Value_Struct) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Value_Variant struct {
    _0 int
    _1 string
    _2 int
    _3 *_goml_vec_Tuple2_string__pkg_std__serde__Value
}

func (_ _pkg_std__serde__Value_Variant) is_pkg_std__serde__Value() {}

type _pkg_std__serde__Schema interface {
    is_pkg_std__serde__Schema()
}

type _goml_Any struct {}

func (_ _goml_Any) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__Schema_Unit struct {}

func (_ _pkg_std__serde__Schema_Unit) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__Schema_Bool struct {}

func (_ _pkg_std__serde__Schema_Bool) is_pkg_std__serde__Schema() {}

type _goml_Integer struct {
    _0 bool
    _1 int
}

func (_ _goml_Integer) is_pkg_std__serde__Schema() {}

type _goml_Float struct {
    _0 int
}

func (_ _goml_Float) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__Schema_String struct {}

func (_ _pkg_std__serde__Schema_String) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__Schema_Char struct {}

func (_ _pkg_std__serde__Schema_Char) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__Schema_Sequence struct {
    _0 *_goml_vec__pkg_std__serde__Schema
}

func (_ _pkg_std__serde__Schema_Sequence) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__Schema_Tuple struct {
    _0 *_goml_vec__pkg_std__serde__Schema
}

func (_ _pkg_std__serde__Schema_Tuple) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__Schema_Optional struct {
    _0 *_goml_vec__pkg_std__serde__Schema
}

func (_ _pkg_std__serde__Schema_Optional) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__Schema_Struct struct {
    _0 *_goml_vec_Tuple2_string__pkg_std__serde__Schema
}

func (_ _pkg_std__serde__Schema_Struct) is_pkg_std__serde__Schema() {}

type _goml_Enum struct {
    _0 *_goml_vec__pkg_std__serde__VariantSchema
}

func (_ _goml_Enum) is_pkg_std__serde__Schema() {}

type _pkg_std__serde__ValueDeserializeFrame interface {
    is_pkg_std__serde__ValueDeserializeFrame()
}

type _pkg_std__serde__ValueDeserializeFrame_Optional struct {}

func (_ _pkg_std__serde__ValueDeserializeFrame_Optional) is_pkg_std__serde__ValueDeserializeFrame() {}

type _pkg_std__serde__ValueDeserializeFrame_Sequence struct {
    _0 *_goml_vec__pkg_std__serde__Value
    _1 *_goml_ref_int
}

func (_ _pkg_std__serde__ValueDeserializeFrame_Sequence) is_pkg_std__serde__ValueDeserializeFrame() {}

type _pkg_std__serde__ValueDeserializeFrame_Tuple struct {
    _0 *_goml_vec__pkg_std__serde__Value
    _1 *_goml_ref_int
}

func (_ _pkg_std__serde__ValueDeserializeFrame_Tuple) is_pkg_std__serde__ValueDeserializeFrame() {}

type _pkg_std__serde__ValueDeserializeFrame_Map struct {
    _0 *_goml_vec_Tuple2_22_pkg_std__serde__Value__pkg_std__serde__Value
    _1 *_goml_ref_int
    _2 *_goml_ref_int
}

func (_ _pkg_std__serde__ValueDeserializeFrame_Map) is_pkg_std__serde__ValueDeserializeFrame() {}

type _pkg_std__serde__ValueDeserializeFrame_Struct struct {
    _0 *_goml_vec_Tuple2_string__pkg_std__serde__Value
    _1 *_goml_ref_int
}

func (_ _pkg_std__serde__ValueDeserializeFrame_Struct) is_pkg_std__serde__ValueDeserializeFrame() {}

type _pkg_std__serde__ValueDeserializeFrame_Variant struct {
    _0 int
    _1 *_goml_vec_Tuple2_string__pkg_std__serde__Value
    _2 *_goml_ref_int
    _3 *_goml_ref_bool
}

func (_ _pkg_std__serde__ValueDeserializeFrame_Variant) is_pkg_std__serde__ValueDeserializeFrame() {}

type _pkg_std__serde__ValueSerializeFrame interface {
    is_pkg_std__serde__ValueSerializeFrame()
}

type _pkg_std__serde__ValueSerializeFrame_Optional struct {
    _0 *_goml_vec__pkg_std__serde__Value
    _1 bool
    _2 *_goml_ref_bool
}

func (_ _pkg_std__serde__ValueSerializeFrame_Optional) is_pkg_std__serde__ValueSerializeFrame() {}

type _pkg_std__serde__ValueSerializeFrame_Sequence struct {
    _0 *_goml_vec__pkg_std__serde__Value
    _1 int
    _2 *_goml_ref_bool
}

func (_ _pkg_std__serde__ValueSerializeFrame_Sequence) is_pkg_std__serde__ValueSerializeFrame() {}

type _pkg_std__serde__ValueSerializeFrame_Tuple struct {
    _0 *_goml_vec__pkg_std__serde__Value
    _1 int
    _2 *_goml_ref_bool
}

func (_ _pkg_std__serde__ValueSerializeFrame_Tuple) is_pkg_std__serde__ValueSerializeFrame() {}

type _pkg_std__serde__ValueSerializeFrame_Map struct {
    _0 *_goml_vec_Tuple2_22_pkg_std__serde__Value__pkg_std__serde__Value
    _1 int
    _2 *_goml_ref_int
    _3 *_goml_ref__pkg_Option___std__serde__Value
}

func (_ _pkg_std__serde__ValueSerializeFrame_Map) is_pkg_std__serde__ValueSerializeFrame() {}

type _pkg_std__serde__ValueSerializeFrame_Struct struct {
    _0 *_goml_vec_Tuple2_string__pkg_std__serde__Value
    _1 int
    _2 *_goml_ref_Option__string
}

func (_ _pkg_std__serde__ValueSerializeFrame_Struct) is_pkg_std__serde__ValueSerializeFrame() {}

type _pkg_std__serde__ValueSerializeFrame_Variant struct {
    _0 int
    _1 string
    _2 int
    _3 *_goml_vec_Tuple2_string__pkg_std__serde__Value
    _4 int
    _5 *_goml_ref_Option__string
}

func (_ _pkg_std__serde__ValueSerializeFrame_Variant) is_pkg_std__serde__ValueSerializeFrame() {}

type _pkg_std__text__PositionEncoding uint8

type _pkg_std__text__UnquoteError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__text__QuoteContext uint8

type _pkg_std__text__QuotedElement struct {
    _p1 rune
    _p0 uint8
    _tag uint8
}

type _pkg_std__text__QuoteMode uint8

type _pkg_std__text__ReplaceError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__json__JsonDeserializeFrame interface {
    is_pkg_std__json__JsonDeserializeFrame()
}

type _pkg_std__json__JsonDeserializeFrame_Optional struct {}

func (_ _pkg_std__json__JsonDeserializeFrame_Optional) is_pkg_std__json__JsonDeserializeFrame() {}

type _pkg_std__json__JsonDeserializeFrame_Sequence struct {
    _0 *_goml_ref_bool
    _1 *_goml_ref_bool
    _2 *_goml_ref_int
}

func (_ _pkg_std__json__JsonDeserializeFrame_Sequence) is_pkg_std__json__JsonDeserializeFrame() {}

type _pkg_std__json__JsonDeserializeFrame_Tuple struct {
    _0 int
    _1 *_goml_ref_int
}

func (_ _pkg_std__json__JsonDeserializeFrame_Tuple) is_pkg_std__json__JsonDeserializeFrame() {}

type _pkg_std__json__JsonDeserializeFrame_Map struct {
    _0 *_goml_ref_bool
    _1 *_goml_ref_bool
    _2 *_goml_ref_int
    _3 *_goml_ref_Option__string
}

func (_ _pkg_std__json__JsonDeserializeFrame_Map) is_pkg_std__json__JsonDeserializeFrame() {}

type _pkg_std__json__JsonDeserializeFrame_Struct struct {
    _0 string
    _1 *_goml_ref_bool
    _2 *_goml_ref_bool
    _3 *_goml_ref_Option__string
}

func (_ _pkg_std__json__JsonDeserializeFrame_Struct) is_pkg_std__json__JsonDeserializeFrame() {}

type _pkg_std__json__JsonDeserializeFrame_Variant struct {
    _0 string
    _1 string
    _2 int
    _3 *_goml_ref_int
    _4 *_goml_ref_int
    _5 *_goml_ref_int
    _6 *_goml_ref_bool
    _7 *_goml_ref_bool
    _8 *_goml_ref_bool
}

func (_ _pkg_std__json__JsonDeserializeFrame_Variant) is_pkg_std__json__JsonDeserializeFrame() {}

type _pkg_std__json__Value interface {
    is_pkg_std__json__Value()
}

type _pkg_std__json__Value_Object struct {
    _0 *_goml_vec_Tuple2_string__pkg_std__json__Value
}

func (_ _pkg_std__json__Value_Object) is_pkg_std__json__Value() {}

type _pkg_std__json__Value_Array struct {
    _0 *_goml_vec__pkg_std__json__Value
}

func (_ _pkg_std__json__Value_Array) is_pkg_std__json__Value() {}

type _pkg_std__json__Value_String struct {
    _0 string
}

func (_ _pkg_std__json__Value_String) is_pkg_std__json__Value() {}

type _pkg_std__json__Value_Number struct {
    _0 string
}

func (_ _pkg_std__json__Value_Number) is_pkg_std__json__Value() {}

type _pkg_std__json__Value_Bool struct {
    _0 bool
}

func (_ _pkg_std__json__Value_Bool) is_pkg_std__json__Value() {}

type _pkg_std__json__Value_Null struct {}

func (_ _pkg_std__json__Value_Null) is_pkg_std__json__Value() {}

type _pkg_std__json__JsonSerializeFrame interface {
    is_pkg_std__json__JsonSerializeFrame()
}

type _pkg_std__json__JsonSerializeFrame_Optional struct {
    _0 *_goml_ref_bool
}

func (_ _pkg_std__json__JsonSerializeFrame_Optional) is_pkg_std__json__JsonSerializeFrame() {}

type _pkg_std__json__JsonSerializeFrame_Array struct {
    _0 int
    _1 *_goml_ref_int
    _2 *_goml_ref_bool
}

func (_ _pkg_std__json__JsonSerializeFrame_Array) is_pkg_std__json__JsonSerializeFrame() {}

type _pkg_std__json__JsonSerializeFrame_Map struct {
    _0 int
    _1 *_goml_ref_int
    _2 *_goml_ref_int
}

func (_ _pkg_std__json__JsonSerializeFrame_Map) is_pkg_std__json__JsonSerializeFrame() {}

type _pkg_std__json__JsonSerializeFrame_Struct struct {
    _0 int
    _1 *_goml_ref_int
    _2 *_goml_ref_bool
}

func (_ _pkg_std__json__JsonSerializeFrame_Struct) is_pkg_std__json__JsonSerializeFrame() {}

type _pkg_std__json__JsonSerializeFrame_Variant struct {
    _0 int
    _1 int
    _2 *_goml_ref_int
    _3 *_goml_ref_bool
}

func (_ _pkg_std__json__JsonSerializeFrame_Variant) is_pkg_std__json__JsonSerializeFrame() {}

type _pkg_std__json__LimitKind uint8

type _pkg_std__json__ErrorKind struct {
    _p0 _pkg_std__json__LimitKind
    _tag uint8
}

type _pkg_std__json__PathSegment interface {
    is_pkg_std__json__PathSegment()
}

type _goml_Field struct {
    _0 string
}

func (_ _goml_Field) is_pkg_std__json__PathSegment() {}

type _pkg_std__json__PathSegment_Index struct {
    _0 int
}

func (_ _pkg_std__json__PathSegment_Index) is_pkg_std__json__PathSegment() {}

type _pkg_std__json__PathSegment_Variant struct {
    _0 string
}

func (_ _pkg_std__json__PathSegment_Variant) is_pkg_std__json__PathSegment() {}

type _pkg_std__json__Token struct {
    _p0 string
    _p1 bool
    _tag uint8
}

type _pkg_std__json__StreamDirection uint8

type _pkg_std__json__TokenContainer uint8

type _pkg_std__json__StreamDeserializeKind uint8

type _pkg_std__json__StreamDeserializeState uint8

type _pkg_std__json__StreamSerializeKind struct {
    _p0 int
    _tag uint8
}

type _pkg_std__json__StreamSerializeState uint8

type _pkg_std__json__ValueEncodeFrame interface {
    is_pkg_std__json__ValueEncodeFrame()
}

type _pkg_std__json__ValueEncodeFrame_Array struct {
    _0 *_goml_vec__pkg_std__json__Value
    _1 int
    _2 *_goml_ref_int
}

func (_ _pkg_std__json__ValueEncodeFrame_Array) is_pkg_std__json__ValueEncodeFrame() {}

type _pkg_std__json__ValueEncodeFrame_Object struct {
    _0 *_goml_vec_Tuple2_string__pkg_std__json__Value
    _1 int
    _2 *_goml_ref_int
}

func (_ _pkg_std__json__ValueEncodeFrame_Object) is_pkg_std__json__ValueEncodeFrame() {}

type _pkg_Result___std__json__Value___string struct {
    _p0 _pkg_std__json__Value
    _p1 string
    _tag uint8
}

type _pkg_Option___std__json__Value struct {
    _p0 _pkg_std__json__Value
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Option__bool uint8

type _goml_Result__string__string struct {
    _p0 string
    _tag uint8
}

type _goml_Option__char uint64

type _goml_Result__unit__string struct {
    _p0 string
    _tag uint8
}

type _goml_Result__u32__string struct {
    _p1 string
    _p0 uint32
    _tag uint8
}

type _goml_Option__u32 uint64

type _goml_Option__tuple_isize_and_isize struct {
    _p0 _goml_Tuple2_int_int
    _tag uint8
}

type _pkg_Option___std__serde__Value struct {
    _p0 _pkg_std__serde__Value
    _tag uint8
}

type _pkg_Option___std__utf8__Utf8Error struct {
    _p0 _pkg_std__utf8__Utf8Error
    _tag uint8
}

type _pkg_Result___isize___std__io__TransferError interface {
    is_pkg_Result___isize___std__io__TransferError()
}

type _pkg_Result___isize___std__io__TransferError_Ok struct {
    _0 int
}

func (_ _pkg_Result___isize___std__io__TransferError_Ok) is_pkg_Result___isize___std__io__TransferError() {}

type _pkg_Result___isize___std__io__TransferError_Err struct {
    _0 _pkg_std__io__TransferError
}

func (_ _pkg_Result___isize___std__io__TransferError_Err) is_pkg_Result___isize___std__io__TransferError() {}

type _pkg_Option___std__io__Error interface {
    is_pkg_Option___std__io__Error()
}

type _pkg_Option___std__io__Error_None struct {}

func (_ _pkg_Option___std__io__Error_None) is_pkg_Option___std__io__Error() {}

type _pkg_Option___std__io__Error_Some struct {
    _0 _pkg_std__io__Error
}

func (_ _pkg_Option___std__io__Error_Some) is_pkg_Option___std__io__Error() {}

type _pkg_Option___Option___std__io__Error struct {
    _p0 _pkg_Option___std__io__Error
    _tag uint8
}

type _pkg_Option___std__io__PipePacket struct {
    _p0 _pkg_std__io__PipePacket
    _tag uint8
}

type _pkg_Option___std__json__FailureDescriptor interface {
    is_pkg_Option___std__json__FailureDescriptor()
}

type _pkg_Option___std__json__FailureDescriptor_None struct {}

func (_ _pkg_Option___std__json__FailureDescriptor_None) is_pkg_Option___std__json__FailureDescriptor() {}

type _pkg_Option___std__json__FailureDescriptor_Some struct {
    _0 _pkg_std__json__FailureDescriptor
}

func (_ _pkg_Option___std__json__FailureDescriptor_Some) is_pkg_Option___std__json__FailureDescriptor() {}

func main0() struct{} {
    var t0 _pkg_Result___std__json__Value___string = std_json_parse("{\"name\":\"goml\",\"version\":1,\"stable\":true}")
    var t1 _pkg_std__json__Value
    switch t0._tag {
    case 0:
        var t36 _pkg_std__json__Value = t0._p0
        t1 = t36
    case 1:
        var t37 string = t0._p1
        var t38 string = _goml_ToString_string_to_string(t37)
        _goml_runtime_core_string_println(t38)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
    var t2 _pkg_Option___std__json__Value = std_json_field(t1, "name")
    Shared_k1:
    for {
        switch t2._tag {
        case 0:
            var value_4 string = "missing name"
            var t27 string = _goml_ToString_string_to_string(value_4)
            _goml_runtime_core_string_println(t27)
            break Shared_k1
        case 1:
            var t29 _pkg_std__json__Value = t2._p0
            var t32 string
            Shared_commute_arm2:
            for {
                Shared_commute_arm3:
                for {
                    switch t29.(type) {
                    case _pkg_std__json__Value_String:
                        var t35 string = t29.(_pkg_std__json__Value_String)._0
                        t32 = t35
                        break Shared_commute_arm3
                    default:
                        break Shared_commute_arm2
                    }
                }
                var t33 string = _goml_ToString_string_to_string(t32)
                _goml_runtime_core_string_println(t33)
                break Shared_k1
            }
            var value_5 string = "invalid name"
            var t30 string = _goml_ToString_string_to_string(value_5)
            _goml_runtime_core_string_println(t30)
            break Shared_k1
        default:
            panic("non-exhaustive match")
        }
    }
    var t3 _pkg_Option___std__json__Value = std_json_field(t1, "version")
    switch t3._tag {
    case 0:
        var value_2 string = "missing version"
        var t16 string = _goml_ToString_string_to_string(value_2)
        _goml_runtime_core_string_println(t16)
    case 1:
        var t18 _pkg_std__json__Value = t3._p0
        var t19 _goml_Option__isize
        switch t18.(type) {
        case _pkg_std__json__Value_Number:
            var t25 string = t18.(_pkg_std__json__Value_Number)._0
            var t26 _goml_Option__isize = std_json_parse_json_int_text(t25)
            t19 = t26
        default:
            t19 = _goml_Option__isize{
                _tag: 0,
            }
        }
        switch t19._tag {
        case 0:
            var value_3 string = "invalid version"
            var t20 string = _goml_ToString_string_to_string(value_3)
            _goml_runtime_core_string_println(t20)
        case 1:
            var t22 int = t19._p0
            var t23 string = _goml_ToString_isize_to_string(t22)
            _goml_runtime_core_string_println(t23)
        default:
            panic("non-exhaustive match")
        }
    default:
        panic("non-exhaustive match")
    }
    var t4 _pkg_Option___std__json__Value = std_json_field(t1, "stable")
    Shared_k3:
    for {
        switch t4._tag {
        case 0:
            var value string = "missing stable"
            var t7 string = _goml_ToString_string_to_string(value)
            _goml_runtime_core_string_println(t7)
            break Shared_k3
        case 1:
            var t9 _pkg_std__json__Value = t4._p0
            var t12 bool
            Shared_commute_arm0:
            for {
                Shared_commute_arm1:
                for {
                    switch t9.(type) {
                    case _pkg_std__json__Value_Bool:
                        var t15 bool = t9.(_pkg_std__json__Value_Bool)._0
                        t12 = t15
                        break Shared_commute_arm1
                    default:
                        break Shared_commute_arm0
                    }
                }
                var t13 string = _goml_ToString_bool_to_string(t12)
                _goml_runtime_core_string_println(t13)
                break Shared_k3
            }
            var value_1 string = "invalid stable"
            var t10 string = _goml_ToString_string_to_string(value_1)
            _goml_runtime_core_string_println(t10)
            break Shared_k3
        default:
            panic("non-exhaustive match")
        }
    }
    var t5 string = std_json_encode(t1)
    println__T_string(t5)
    return struct{}{}
}

func std_json_parse(input string) _pkg_Result___std__json__Value___string {
    var parser _pkg_std__json__JsonParser
    var t20 *_goml_ref_int = _goml_Ref_isize_new(0)
    var t21 _pkg_std__json__JsonParser = _pkg_std__json__JsonParser{
        input: input,
        index: t20,
    }
    parser = t21
    var t0 _pkg_Result___std__json__Value___string = std_json_parse_json_value(parser)
    var t1 _pkg_std__json__Value
    switch t0._tag {
    case 0:
        var t17 _pkg_std__json__Value = t0._p0
        t1 = t17
    case 1:
        var t18 string = t0._p1
        var t19 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p1: t18,
            _tag: 1,
        }
        return t19
    default:
        panic("non-exhaustive match")
    }
    std_json_skip_json_whitespace(parser)
    var t2 *_goml_ref_int = parser.index
    var t3 int
    var t16 int = ref_get__int(t2)
    t3 = t16
    var t4 int
    var t15 int = _goml_runtime_core_string_len(input)
    t4 = t15
    var t5 bool = t3 == t4
    if t5 {
        var t6 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p0: t1,
            _tag: 0,
        }
        return t6
    } else {
        var t7 string
        var message string = "trailing JSON data"
        var t9 string = "" + message
        var t10 string = t9 + " at byte "
        var t11 *_goml_ref_int = parser.index
        var t12 int = _goml_Ref_isize_get(t11)
        var t13 string = _goml_ToString_isize_to_string(t12)
        var t14 string = t10 + t13
        t7 = t14
        var t8 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p1: t7,
            _tag: 1,
        }
        return t8
    }
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func std_json_field(value _pkg_std__json__Value, name string) _pkg_Option___std__json__Value {
    switch value.(type) {
    case _pkg_std__json__Value_Object:
        var t0 *_goml_vec_Tuple2_string__pkg_std__json__Value = value.(_pkg_std__json__Value_Object)._0
        var for_limit int = vec_len__Tuple2_string__pkg_std__json__Value(t0)
        var for_index int = 0
        Loop_loop0:
        for {
            var t1 bool = for_index < for_limit
            if t1 {
                var for_item _goml_Tuple2_string__pkg_std__json__Value = vec_get__Tuple2_string__pkg_std__json__Value(t0, for_index)
                var t2 int = for_index + 1
                for_index = t2
                var t3 string = for_item._0
                var t4 bool = t3 == name
                if t4 {
                    var t5 _pkg_std__json__Value = for_item._1
                    var t6 _pkg_Option___std__json__Value = _pkg_Option___std__json__Value{
                        _p0: t5,
                        _tag: 1,
                    }
                    return t6
                } else {
                    continue
                }
            } else {
                break Loop_loop0
            }
        }
        return _pkg_Option___std__json__Value{
            _tag: 0,
        }
    default:
        return _pkg_Option___std__json__Value{
            _tag: 0,
        }
    }
}

func std_json_encode(value _pkg_std__json__Value) string {
    var builder _pkg_std__text__StringBuilder
    var t3 *_goml_vec_uint8 = _goml_Vec_u8_new()
    var t4 _pkg_std__text__StringBuilder = _pkg_std__text__StringBuilder{
        values: t3,
    }
    builder = t4
    std_json_write_json_value(builder, value)
    var t0 *_goml_vec_uint8 = builder.values
    var t1 _goml_Tuple2_bool_string = string_from_utf8(t0)
    var t2 string = t1._1
    return t2
}

func std_json_parse_json_value(value _pkg_std__json__JsonParser) _pkg_Result___std__json__Value___string {
    std_json_skip_json_whitespace(value)
    var t0 *_goml_ref_int = value.index
    var t1 int = _goml_Ref_isize_get(t0)
    var t2 string = value.input
    var t3 int = string_byte_len(t2)
    var t4 bool = t1 >= t3
    if t4 {
        var t5 string
        var message string = "expected JSON value"
        var t7 string = "" + message
        var t8 string = t7 + " at byte "
        var t9 *_goml_ref_int = value.index
        var t10 int = _goml_Ref_isize_get(t9)
        var t11 string = _goml_ToString_isize_to_string(t10)
        var t12 string = t8 + t11
        t5 = t12
        var t6 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p1: t5,
            _tag: 1,
        }
        return t6
    } else {
        var t13 string = value.input
        var t14 *_goml_ref_int = value.index
        var t15 int = _goml_Ref_isize_get(t14)
        var t16 uint8 = string_byte_get(t13, t15)
        switch t16 {
        case 123:
            var t17 _pkg_Result___std__json__Value___string = std_json_parse_json_object(value)
            return t17
        case 91:
            var t18 _pkg_Result___std__json__Value___string = std_json_parse_json_array(value)
            return t18
        case 34:
            var t19 _goml_Result__string__string = std_json_parse_json_string(value)
            var t20 closure_env_std_json_parse_json_value_0 = closure_env_std_json_parse_json_value_0{}
            var t21 func(string) _pkg_std__json__Value = func(p0 string) _pkg_std__json__Value {
                return closure_std_json_parse_json_value_0_apply(t20, p0)
            }
            switch t19._tag {
            case 0:
                var t22 string = t19._p0
                var t23 _pkg_std__json__Value = t21(t22)
                var t24 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p0: t23,
                    _tag: 0,
                }
                return t24
            case 1:
                var t25 string = t19._p0
                var t26 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t25,
                    _tag: 1,
                }
                return t26
            default:
                panic("non-exhaustive match")
            }
        case 116:
            var t27 _pkg_std__json__Value = _pkg_std__json__Value_Bool{
                _0: true,
            }
            var expected string = "true"
            var t28 bool = std_json_json_literal_matches(value, expected)
            if t28 {
                var t29 *_goml_ref_int = value.index
                var t30 *_goml_ref_int = value.index
                var t31 int = _goml_Ref_isize_get(t30)
                var t32 int = string_byte_len(expected)
                var t33 int = t31 + t32
                _goml_Ref_isize_set(t29, t33)
                var t35 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p0: t27,
                    _tag: 0,
                }
                return t35
            } else {
                var t36 string = std_json_json_error(value, "invalid literal")
                var t37 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t36,
                    _tag: 1,
                }
                return t37
            }
        case 102:
            var t38 _pkg_std__json__Value = _pkg_std__json__Value_Bool{
                _0: false,
            }
            var expected_1 string = "false"
            var t39 bool = std_json_json_literal_matches(value, expected_1)
            if t39 {
                var t40 *_goml_ref_int = value.index
                var t41 *_goml_ref_int = value.index
                var t42 int = _goml_Ref_isize_get(t41)
                var t43 int = string_byte_len(expected_1)
                var t44 int = t42 + t43
                _goml_Ref_isize_set(t40, t44)
                var t46 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p0: t38,
                    _tag: 0,
                }
                return t46
            } else {
                var t47 string = std_json_json_error(value, "invalid literal")
                var t48 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t47,
                    _tag: 1,
                }
                return t48
            }
        case 110:
            var t49 _pkg_Result___std__json__Value___string = std_json_parse_json_literal(value, "null", _pkg_std__json__Value_Null{})
            return t49
        default:
            var t50 bool = t16 == 45
            var t51 bool
            if t50 {
                t51 = true
            } else {
                var t55 bool = t16 >= 48
                if t55 {
                    var t56 bool = t16 <= 57
                    t51 = t56
                } else {
                    t51 = false
                }
            }
            if t51 {
                var t52 _pkg_Result___std__json__Value___string = std_json_parse_json_number(value)
                return t52
            } else {
                var t53 string = std_json_json_error(value, "unexpected JSON token")
                var t54 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t53,
                    _tag: 1,
                }
                return t54
            }
        }
    }
}

func std_json_skip_json_whitespace(value _pkg_std__json__JsonParser) struct{} {
    Loop_loop0:
    for {
        var t0 *_goml_ref_int = value.index
        var t1 int
        var t25 int = ref_get__int(t0)
        t1 = t25
        var t2 string = value.input
        var t3 int
        var t24 int = _goml_runtime_core_string_len(t2)
        t3 = t24
        var t4 bool = t1 < t3
        var t5 bool
        if t4 {
            var t12 string = value.input
            var t13 *_goml_ref_int = value.index
            var t14 int
            var t23 int = ref_get__int(t13)
            t14 = t23
            var t15 uint8
            var t22 uint8 = _goml_runtime_core_string_byte_get(t12, t14)
            t15 = t22
            var t16 bool = t15 == 9
            var t17 bool
            if t16 {
                t17 = true
            } else {
                var t21 bool = t15 == 10
                t17 = t21
            }
            var t18 bool
            if t17 {
                t18 = true
            } else {
                var t20 bool = t15 == 13
                t18 = t20
            }
            if t18 {
                t5 = true
            } else {
                var t19 bool = t15 == 32
                t5 = t19
            }
        } else {
            t5 = false
        }
        if t5 {
            var t6 *_goml_ref_int = value.index
            var t7 *_goml_ref_int = value.index
            var t8 int
            var t11 int = ref_get__int(t7)
            t8 = t11
            var t9 int = t8 + 1
            ref_set__int(t6, t9)
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    var t0 int = ref_get__int(self)
    return t0
}

func string_byte_len(self string) int {
    var t0 int = _goml_runtime_core_string_len(self)
    return t0
}

func std_json_json_error(value _pkg_std__json__JsonParser, message string) string {
    var t0 string = "" + message
    var t1 string = t0 + " at byte "
    var t2 *_goml_ref_int = value.index
    var t3 int
    var t7 int = ref_get__int(t2)
    t3 = t7
    var t4 string
    var t6 string = __goml_builtin_int_to_string(t3)
    t4 = t6
    var t5 string = t1 + t4
    return t5
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func std_json_parse_json_int_text(value string) _goml_Option__isize {
    var t0 int
    var t32 int = _goml_runtime_core_string_len(value)
    t0 = t32
    var t1 bool = t0 == 0
    if t1 {
        return _goml_Option__isize{
            _tag: 0,
        }
    } else {}
    var t2 uint8
    var index_1 int = 0
    var t31 uint8 = _goml_runtime_core_string_byte_get(value, index_1)
    t2 = t31
    var negative bool = t2 == 45
    var t3 int
    if negative {
        t3 = 1
    } else {
        t3 = 0
    }
    var index int = t3
    var t4 int
    var t30 int = _goml_runtime_core_string_len(value)
    t4 = t30
    var t5 bool = index == t4
    if t5 {
        return _goml_Option__isize{
            _tag: 0,
        }
    } else {}
    var t6 uint64
    if negative {
        t6 = 9223372036854775808
    } else {
        t6 = 9223372036854775807
    }
    var result uint64 = 0
    Loop_loop0:
    for {
        var t15 int
        var t29 int = _goml_runtime_core_string_len(value)
        t15 = t29
        var t16 bool = index < t15
        if t16 {
            var byte_ uint8
            var t28 uint8 = _goml_runtime_core_string_byte_get(value, index)
            byte_ = t28
            var t17 bool = byte_ < 48
            var t18 bool
            if t17 {
                t18 = true
            } else {
                var t27 bool = byte_ > 57
                t18 = t27
            }
            if t18 {
                return _goml_Option__isize{
                    _tag: 0,
                }
            } else {}
            var t19 uint8 = byte_ - 48
            var digit uint64 = uint64(uint8(t19))
            var t20 uint64 = t6 - digit
            var t21 uint64 = t20 / 10
            var t22 bool = result > t21
            if t22 {
                return _goml_Option__isize{
                    _tag: 0,
                }
            } else {}
            var t23 uint64 = result * 10
            var t24 uint64 = t23 + digit
            result = t24
            var compound_old int = index
            var compound_value int = 1
            var t25 int = compound_old + compound_value
            index = t25
            continue
        } else {
            break Loop_loop0
        }
    }
    if negative {
        var t7 bool = result == 9223372036854775808
        if t7 {
            var t8_lhs int = -9223372036854775807
            var t8_rhs int = 1
            var t8 int = t8_lhs - t8_rhs
            var t9 _goml_Option__isize = _goml_Option__isize{
                _p0: t8,
                _tag: 1,
            }
            return t9
        } else {
            var t10 int = int(uint64(result))
            var t11 int = 0 - t10
            var t12 _goml_Option__isize = _goml_Option__isize{
                _p0: t11,
                _tag: 1,
            }
            return t12
        }
    } else {
        var t13 int = int(uint64(result))
        var t14 _goml_Option__isize = _goml_Option__isize{
            _p0: t13,
            _tag: 1,
        }
        return t14
    }
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func std_text_StringBuilder_new() _pkg_std__text__StringBuilder {
    var t0 *_goml_vec_uint8
    var t2 *_goml_vec_uint8 = vec_new__uint8()
    t0 = t2
    var t1 _pkg_std__text__StringBuilder = _pkg_std__text__StringBuilder{
        values: t0,
    }
    return t1
}

func std_json_write_json_value(builder _pkg_std__text__StringBuilder, value _pkg_std__json__Value) struct{} {
    switch value.(type) {
    case _pkg_std__json__Value_Object:
        var t0 *_goml_vec_Tuple2_string__pkg_std__json__Value = value.(_pkg_std__json__Value_Object)._0
        var value_4 rune = 123
        var t14 string = char_to_string(value_4)
        std_text_StringBuilder_write_string(builder, t14)
        var index int = 0
        var for_limit int = vec_len__Tuple2_string__pkg_std__json__Value(t0)
        var for_index int = 0
        Loop_loop0:
        for {
            var t3 bool = for_index < for_limit
            if t3 {
                var for_item _goml_Tuple2_string__pkg_std__json__Value = vec_get__Tuple2_string__pkg_std__json__Value(t0, for_index)
                var t4 int = for_index + 1
                for_index = t4
                var t5 bool = index > 0
                if t5 {
                    var value_3 rune = 44
                    var t12 string = char_to_string(value_3)
                    std_text_StringBuilder_write_string(builder, t12)
                } else {}
                var t6 string = for_item._0
                std_json_write_json_string(builder, t6)
                var value_2 rune = 58
                var t10 string = char_to_string(value_2)
                std_text_StringBuilder_write_string(builder, t10)
                var t7 _pkg_std__json__Value = for_item._1
                std_json_write_json_value(builder, t7)
                var compound_old int = index
                var compound_value int = 1
                var t8 int = compound_old + compound_value
                index = t8
                continue
            } else {
                break Loop_loop0
            }
        }
        var value_1 rune = 125
        var t1 string = char_to_string(value_1)
        std_text_StringBuilder_write_string(builder, t1)
        return struct{}{}
    case _pkg_std__json__Value_Array:
        var t16 *_goml_vec__pkg_std__json__Value = value.(_pkg_std__json__Value_Array)._0
        var value_7 rune = 91
        var t26 string = char_to_string(value_7)
        std_text_StringBuilder_write_string(builder, t26)
        var index_1 int = 0
        var for_limit_1 int = vec_len___pkg_std__json__Value(t16)
        var for_index_1 int = 0
        Loop_loop1:
        for {
            var t19 bool = for_index_1 < for_limit_1
            if t19 {
                var for_item_1 _pkg_std__json__Value = vec_get___pkg_std__json__Value(t16, for_index_1)
                var t20 int = for_index_1 + 1
                for_index_1 = t20
                var t21 bool = index_1 > 0
                if t21 {
                    var value_6 rune = 44
                    var t24 string = char_to_string(value_6)
                    std_text_StringBuilder_write_string(builder, t24)
                } else {}
                std_json_write_json_value(builder, for_item_1)
                var compound_old_1 int = index_1
                var compound_value_1 int = 1
                var t22 int = compound_old_1 + compound_value_1
                index_1 = t22
                continue
            } else {
                break Loop_loop1
            }
        }
        var value_5 rune = 93
        var t17 string = char_to_string(value_5)
        std_text_StringBuilder_write_string(builder, t17)
        return struct{}{}
    case _pkg_std__json__Value_String:
        var t28 string = value.(_pkg_std__json__Value_String)._0
        std_json_write_json_string(builder, t28)
        return struct{}{}
    case _pkg_std__json__Value_Number:
        var t30 string = value.(_pkg_std__json__Value_Number)._0
        std_text_StringBuilder_write_string(builder, t30)
        return struct{}{}
    case _pkg_std__json__Value_Bool:
        var t32 bool = value.(_pkg_std__json__Value_Bool)._0
        var t33 string
        if t32 {
            t33 = "true"
        } else {
            t33 = "false"
        }
        std_text_StringBuilder_write_string(builder, t33)
        return struct{}{}
    case _pkg_std__json__Value_Null:
        std_text_StringBuilder_write_string(builder, "null")
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    var t0 *_goml_ref_int = ref__int(value)
    return t0
}

func string_byte_get(self string, index int) uint8 {
    var t0 uint8 = _goml_runtime_core_string_byte_get(self, index)
    return t0
}

func std_json_parse_json_object(value _pkg_std__json__JsonParser) _pkg_Result___std__json__Value___string {
    var t0 *_goml_ref_int = value.index
    var t1 *_goml_ref_int = value.index
    var t2 int = _goml_Ref_isize_get(t1)
    var t3 int = t2 + 1
    _goml_Ref_isize_set(t0, t3)
    std_json_skip_json_whitespace(value)
    var result *_goml_vec_Tuple2_string__pkg_std__json__Value = _goml_Vec_string_std_json_Value_new()
    var t4 *_goml_ref_int = value.index
    var t5 int = _goml_Ref_isize_get(t4)
    var t6 string = value.input
    var t7 int = string_byte_len(t6)
    var t8 bool = t5 < t7
    var t9 bool
    if t8 {
        var t110 string = value.input
        var t111 *_goml_ref_int = value.index
        var t112 int
        var t116 int = ref_get__int(t111)
        t112 = t116
        var t113 uint8
        var t115 uint8 = _goml_runtime_core_string_byte_get(t110, t112)
        t113 = t115
        var t114 bool = t113 == 125
        t9 = t114
    } else {
        t9 = false
    }
    if t9 {
        var t102 *_goml_ref_int = value.index
        var t103 *_goml_ref_int = value.index
        var t104 int
        var t109 int = ref_get__int(t103)
        t104 = t109
        var t105 int = t104 + 1
        ref_set__int(t102, t105)
        var t106 _pkg_std__json__Value = _pkg_std__json__Value_Object{
            _0: result,
        }
        var t107 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p0: t106,
            _tag: 0,
        }
        return t107
    } else {}
    Loop_loop0:
    for {
        var t12 *_goml_ref_int = value.index
        var t13 int = _goml_Ref_isize_get(t12)
        var t14 string = value.input
        var t15 int = string_byte_len(t14)
        var t16 bool = t13 < t15
        if t16 {
            var t17 _goml_Result__string__string = std_json_parse_json_string(value)
            var t18 string
            switch t17._tag {
            case 0:
                var t99 string = t17._p0
                t18 = t99
            case 1:
                var t100 string = t17._p0
                var t101 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t100,
                    _tag: 1,
                }
                return t101
            default:
                panic("non-exhaustive match")
            }
            std_json_skip_json_whitespace(value)
            var t19 *_goml_ref_int = value.index
            var t20 int = _goml_Ref_isize_get(t19)
            var t21 string = value.input
            var t22 int = string_byte_len(t21)
            var t23 bool = t20 >= t22
            var t24 bool
            if t23 {
                t24 = true
            } else {
                var t92 string = value.input
                var t93 *_goml_ref_int = value.index
                var t94 int
                var t98 int = ref_get__int(t93)
                t94 = t98
                var t95 uint8
                var t97 uint8 = _goml_runtime_core_string_byte_get(t92, t94)
                t95 = t97
                var t96 bool = t95 != 58
                t24 = t96
            }
            if t24 {
                var t78 string
                var message_2 string = "expected object colon"
                var t80 string = "" + message_2
                var t81 string = t80 + " at byte "
                var t82 *_goml_ref_int = value.index
                var t83 int = _goml_Ref_isize_get(t82)
                var t84 string = _goml_ToString_isize_to_string(t83)
                var t85 string = t81 + t84
                t78 = t85
                var t79 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t78,
                    _tag: 1,
                }
                return t79
            } else {
                var t86 *_goml_ref_int = value.index
                var t87 *_goml_ref_int = value.index
                var t88 int
                var t91 int = ref_get__int(t87)
                t88 = t91
                var t89 int = t88 + 1
                ref_set__int(t86, t89)
            }
            std_json_skip_json_whitespace(value)
            var t25 _pkg_Result___std__json__Value___string = std_json_parse_json_value(value)
            var t26 _pkg_std__json__Value
            switch t25._tag {
            case 0:
                var t75 _pkg_std__json__Value = t25._p0
                t26 = t75
            case 1:
                var t76 string = t25._p1
                var t77 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t76,
                    _tag: 1,
                }
                return t77
            default:
                panic("non-exhaustive match")
            }
            var t27 _goml_Tuple2_string__pkg_std__json__Value = _goml_Tuple2_string__pkg_std__json__Value{
                _0: t18,
                _1: t26,
            }
            _goml_Vec_string_std_json_Value_push(result, t27)
            std_json_skip_json_whitespace(value)
            var t28 *_goml_ref_int = value.index
            var t29 int = _goml_Ref_isize_get(t28)
            var t30 string = value.input
            var t31 int = string_byte_len(t30)
            var t32 bool = t29 >= t31
            if t32 {
                var t33 string
                var message string = "unterminated object"
                var t35 string = "" + message
                var t36 string = t35 + " at byte "
                var t37 *_goml_ref_int = value.index
                var t38 int = _goml_Ref_isize_get(t37)
                var t39 string = _goml_ToString_isize_to_string(t38)
                var t40 string = t36 + t39
                t33 = t40
                var t34 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t33,
                    _tag: 1,
                }
                return t34
            } else {
                var t41 string = value.input
                var t42 *_goml_ref_int = value.index
                var t43 int = _goml_Ref_isize_get(t42)
                var t44 uint8 = string_byte_get(t41, t43)
                var t45 bool = t44 == 125
                if t45 {
                    var t46 *_goml_ref_int = value.index
                    var t47 *_goml_ref_int = value.index
                    var t48 int
                    var t53 int = ref_get__int(t47)
                    t48 = t53
                    var t49 int = t48 + 1
                    ref_set__int(t46, t49)
                    var t50 _pkg_std__json__Value = _pkg_std__json__Value_Object{
                        _0: result,
                    }
                    var t51 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                        _p0: t50,
                        _tag: 0,
                    }
                    return t51
                } else {
                    var t54 string = value.input
                    var t55 *_goml_ref_int = value.index
                    var t56 int = _goml_Ref_isize_get(t55)
                    var t57 uint8
                    var t74 uint8 = _goml_runtime_core_string_byte_get(t54, t56)
                    t57 = t74
                    var t58 bool = t57 == 44
                    if t58 {
                        var t59 *_goml_ref_int = value.index
                        var t60 *_goml_ref_int = value.index
                        var t61 int
                        var t65 int = ref_get__int(t60)
                        t61 = t65
                        var t62 int = t61 + 1
                        ref_set__int(t59, t62)
                        std_json_skip_json_whitespace(value)
                        continue
                    } else {
                        var t66 string
                        var message_1 string = "expected object separator"
                        var t68 string = "" + message_1
                        var t69 string = t68 + " at byte "
                        var t70 *_goml_ref_int = value.index
                        var t71 int = _goml_Ref_isize_get(t70)
                        var t72 string = _goml_ToString_isize_to_string(t71)
                        var t73 string = t69 + t72
                        t66 = t73
                        var t67 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                            _p1: t66,
                            _tag: 1,
                        }
                        return t67
                    }
                }
            }
        } else {
            break Loop_loop0
        }
    }
    var t10 string = std_json_json_error(value, "unterminated object")
    var t11 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
        _p1: t10,
        _tag: 1,
    }
    return t11
}

func std_json_parse_json_array(value _pkg_std__json__JsonParser) _pkg_Result___std__json__Value___string {
    var t0 *_goml_ref_int = value.index
    var t1 *_goml_ref_int = value.index
    var t2 int = _goml_Ref_isize_get(t1)
    var t3 int = t2 + 1
    _goml_Ref_isize_set(t0, t3)
    std_json_skip_json_whitespace(value)
    var result *_goml_vec__pkg_std__json__Value = _goml_Vec_std_json_Value_new()
    var t4 *_goml_ref_int = value.index
    var t5 int = _goml_Ref_isize_get(t4)
    var t6 string = value.input
    var t7 int = string_byte_len(t6)
    var t8 bool = t5 < t7
    var t9 bool
    if t8 {
        var t85 string = value.input
        var t86 *_goml_ref_int = value.index
        var t87 int
        var t91 int = ref_get__int(t86)
        t87 = t91
        var t88 uint8
        var t90 uint8 = _goml_runtime_core_string_byte_get(t85, t87)
        t88 = t90
        var t89 bool = t88 == 93
        t9 = t89
    } else {
        t9 = false
    }
    if t9 {
        var t77 *_goml_ref_int = value.index
        var t78 *_goml_ref_int = value.index
        var t79 int
        var t84 int = ref_get__int(t78)
        t79 = t84
        var t80 int = t79 + 1
        ref_set__int(t77, t80)
        var t81 _pkg_std__json__Value = _pkg_std__json__Value_Array{
            _0: result,
        }
        var t82 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p0: t81,
            _tag: 0,
        }
        return t82
    } else {}
    Loop_loop0:
    for {
        var t12 *_goml_ref_int = value.index
        var t13 int
        var t76 int = ref_get__int(t12)
        t13 = t76
        var t14 string = value.input
        var t15 int
        var t75 int = _goml_runtime_core_string_len(t14)
        t15 = t75
        var t16 bool = t13 < t15
        if t16 {
            var t17 _pkg_Result___std__json__Value___string = std_json_parse_json_value(value)
            var t18 _pkg_std__json__Value
            switch t17._tag {
            case 0:
                var t72 _pkg_std__json__Value = t17._p0
                t18 = t72
            case 1:
                var t73 string = t17._p1
                var t74 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t73,
                    _tag: 1,
                }
                return t74
            default:
                panic("non-exhaustive match")
            }
            vec_push___pkg_std__json__Value(result, t18)
            std_json_skip_json_whitespace(value)
            var t19 *_goml_ref_int = value.index
            var t20 int
            var t70 int = ref_get__int(t19)
            t20 = t70
            var t21 string = value.input
            var t22 int
            var t69 int = _goml_runtime_core_string_len(t21)
            t22 = t69
            var t23 bool = t20 >= t22
            if t23 {
                var t24 string
                var message string = "unterminated array"
                var t26 string = "" + message
                var t27 string = t26 + " at byte "
                var t28 *_goml_ref_int = value.index
                var t29 int = _goml_Ref_isize_get(t28)
                var t30 string = _goml_ToString_isize_to_string(t29)
                var t31 string = t27 + t30
                t24 = t31
                var t25 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                    _p1: t24,
                    _tag: 1,
                }
                return t25
            } else {
                var t32 string = value.input
                var t33 *_goml_ref_int = value.index
                var t34 int
                var t68 int = ref_get__int(t33)
                t34 = t68
                var t35 uint8
                var t67 uint8 = _goml_runtime_core_string_byte_get(t32, t34)
                t35 = t67
                var t36 bool = t35 == 93
                if t36 {
                    var t37 *_goml_ref_int = value.index
                    var t38 *_goml_ref_int = value.index
                    var t39 int
                    var t44 int = ref_get__int(t38)
                    t39 = t44
                    var t40 int = t39 + 1
                    ref_set__int(t37, t40)
                    var t41 _pkg_std__json__Value = _pkg_std__json__Value_Array{
                        _0: result,
                    }
                    var t42 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                        _p0: t41,
                        _tag: 0,
                    }
                    return t42
                } else {
                    var t45 string = value.input
                    var t46 *_goml_ref_int = value.index
                    var t47 int
                    var t66 int = ref_get__int(t46)
                    t47 = t66
                    var t48 uint8
                    var t65 uint8 = _goml_runtime_core_string_byte_get(t45, t47)
                    t48 = t65
                    var t49 bool = t48 == 44
                    if t49 {
                        var t50 *_goml_ref_int = value.index
                        var t51 *_goml_ref_int = value.index
                        var t52 int
                        var t56 int = ref_get__int(t51)
                        t52 = t56
                        var t53 int = t52 + 1
                        ref_set__int(t50, t53)
                        std_json_skip_json_whitespace(value)
                        continue
                    } else {
                        var t57 string
                        var message_1 string = "expected array separator"
                        var t59 string = "" + message_1
                        var t60 string = t59 + " at byte "
                        var t61 *_goml_ref_int = value.index
                        var t62 int = _goml_Ref_isize_get(t61)
                        var t63 string = _goml_ToString_isize_to_string(t62)
                        var t64 string = t60 + t63
                        t57 = t64
                        var t58 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
                            _p1: t57,
                            _tag: 1,
                        }
                        return t58
                    }
                }
            }
        } else {
            break Loop_loop0
        }
    }
    var t10 string = std_json_json_error(value, "unterminated array")
    var t11 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
        _p1: t10,
        _tag: 1,
    }
    return t11
}

func std_json_parse_json_string(value _pkg_std__json__JsonParser) _goml_Result__string__string {
    var t0 *_goml_ref_int = value.index
    var t1 int = _goml_Ref_isize_get(t0)
    var t2 string = value.input
    var t3 int = string_byte_len(t2)
    var t4 bool = t1 >= t3
    var t5 bool
    if t4 {
        t5 = true
    } else {
        var t127 string = value.input
        var t128 *_goml_ref_int = value.index
        var t129 int
        var t133 int = ref_get__int(t128)
        t129 = t133
        var t130 uint8
        var t132 uint8 = _goml_runtime_core_string_byte_get(t127, t129)
        t130 = t132
        var t131 bool = t130 != 34
        t5 = t131
    }
    if t5 {
        var t113 string
        var message_1 string = "expected string"
        var t115 string = "" + message_1
        var t116 string = t115 + " at byte "
        var t117 *_goml_ref_int = value.index
        var t118 int = _goml_Ref_isize_get(t117)
        var t119 string = _goml_ToString_isize_to_string(t118)
        var t120 string = t116 + t119
        t113 = t120
        var t114 _goml_Result__string__string = _goml_Result__string__string{
            _p0: t113,
            _tag: 1,
        }
        return t114
    } else {
        var t121 *_goml_ref_int = value.index
        var t122 *_goml_ref_int = value.index
        var t123 int
        var t126 int = ref_get__int(t122)
        t123 = t126
        var t124 int = t123 + 1
        ref_set__int(t121, t124)
    }
    var builder _pkg_std__text__StringBuilder = std_text_StringBuilder_new()
    var t6 *_goml_ref_int = value.index
    var segment int = _goml_Ref_isize_get(t6)
    Loop_loop0:
    for {
        var t9 *_goml_ref_int = value.index
        var t10 int = _goml_Ref_isize_get(t9)
        var t11 string = value.input
        var t12 int = string_byte_len(t11)
        var t13 bool = t10 < t12
        if t13 {
            var t14 string = value.input
            var t15 *_goml_ref_int = value.index
            var t16 int = _goml_Ref_isize_get(t15)
            var byte_ uint8 = string_byte_get(t14, t16)
            var t17 bool = byte_ == 34
            if t17 {
                var t18 *_goml_ref_int = value.index
                var t19 int
                var t39 int = ref_get__int(t18)
                t19 = t39
                var t20 bool = segment < t19
                if t20 {
                    var t32 string = value.input
                    var t33 *_goml_ref_int = value.index
                    var t34 int
                    var t38 int = ref_get__int(t33)
                    t34 = t38
                    var t35 string
                    var t37 string = string_byte_slice_1(t32, segment, t34)
                    t35 = t37
                    std_text_StringBuilder_write_string(builder, t35)
                } else {}
                var t21 *_goml_ref_int = value.index
                var t22 *_goml_ref_int = value.index
                var t23 int
                var t31 int = ref_get__int(t22)
                t23 = t31
                var t24 int = t23 + 1
                ref_set__int(t21, t24)
                var t25 string
                var t27 *_goml_vec_uint8 = builder.values
                var t28 _goml_Tuple2_bool_string = string_from_utf8(t27)
                var t29 string = t28._1
                t25 = t29
                var t26 _goml_Result__string__string = _goml_Result__string__string{
                    _p0: t25,
                    _tag: 0,
                }
                return t26
            } else {
                var t40 bool = byte_ == 92
                if t40 {
                    var t41 *_goml_ref_int = value.index
                    var t42 int = _goml_Ref_isize_get(t41)
                    var t43 bool = segment < t42
                    if t43 {
                        var t98 string = value.input
                        var t99 *_goml_ref_int = value.index
                        var t100 int
                        var t104 int = ref_get__int(t99)
                        t100 = t104
                        var t101 string
                        var t103 string = string_byte_slice_1(t98, segment, t100)
                        t101 = t103
                        std_text_StringBuilder_write_string(builder, t101)
                    } else {}
                    var t44 *_goml_ref_int = value.index
                    var t45 *_goml_ref_int = value.index
                    var t46 int = _goml_Ref_isize_get(t45)
                    var t47 int = t46 + 1
                    _goml_Ref_isize_set(t44, t47)
                    var t48 *_goml_ref_int = value.index
                    var t49 int = _goml_Ref_isize_get(t48)
                    var t50 string = value.input
                    var t51 int = string_byte_len(t50)
                    var t52 bool = t49 >= t51
                    if t52 {
                        var t90 string
                        var message string = "incomplete escape"
                        var t92 string = "" + message
                        var t93 string = t92 + " at byte "
                        var t94 *_goml_ref_int = value.index
                        var t95 int = _goml_Ref_isize_get(t94)
                        var t96 string = _goml_ToString_isize_to_string(t95)
                        var t97 string = t93 + t96
                        t90 = t97
                        var t91 _goml_Result__string__string = _goml_Result__string__string{
                            _p0: t90,
                            _tag: 1,
                        }
                        return t91
                    } else {}
                    var t53 string = value.input
                    var t54 *_goml_ref_int = value.index
                    var t55 int = _goml_Ref_isize_get(t54)
                    var escape uint8 = string_byte_get(t53, t55)
                    var t56 *_goml_ref_int = value.index
                    var t57 *_goml_ref_int = value.index
                    var t58 int = _goml_Ref_isize_get(t57)
                    var t59 int = t58 + 1
                    _goml_Ref_isize_set(t56, t59)
                    var t60 bool = escape == 34
                    if t60 {
                        var value_1 rune = 34
                        var t63 string = char_to_string(value_1)
                        std_text_StringBuilder_write_string(builder, t63)
                    } else {
                        var t65 bool = escape == 92
                        if t65 {
                            var value_2 rune = 92
                            var t66 string = char_to_string(value_2)
                            std_text_StringBuilder_write_string(builder, t66)
                        } else {
                            var t68 bool = escape == 47
                            if t68 {
                                std_text_StringBuilder_write_char(builder, 47)
                            } else {
                                var t70 bool = escape == 98
                                if t70 {
                                    var t71 _goml_Option__char = char_from_u32(8)
                                    switch t71 != _goml_Option__char(0) {
                                    case true:
                                        var t72 rune = rune(uint64(t71) - 1)
                                        std_text_StringBuilder_write_char(builder, t72)
                                    default:
                                    }
                                } else {
                                    var t74 bool = escape == 102
                                    if t74 {
                                        var t75 _goml_Option__char = char_from_u32(12)
                                        switch t75 != _goml_Option__char(0) {
                                        case true:
                                            var t76 rune = rune(uint64(t75) - 1)
                                            std_text_StringBuilder_write_char(builder, t76)
                                        default:
                                        }
                                    } else {
                                        var t78 bool = escape == 110
                                        if t78 {
                                            std_text_StringBuilder_write_char(builder, 10)
                                        } else {
                                            var t80 bool = escape == 114
                                            if t80 {
                                                std_text_StringBuilder_write_char(builder, 13)
                                            } else {
                                                var t82 bool = escape == 116
                                                if t82 {
                                                    std_text_StringBuilder_write_char(builder, 9)
                                                } else {
                                                    var t84 bool = escape == 117
                                                    if t84 {
                                                        var t85 _goml_Result__unit__string = std_json_parse_unicode_escape(value, builder)
                                                        switch t85._tag {
                                                        case 0:
                                                        case 1:
                                                            var t86 string = t85._p0
                                                            var t87 _goml_Result__string__string = _goml_Result__string__string{
                                                                _p0: t86,
                                                                _tag: 1,
                                                            }
                                                            return t87
                                                        default:
                                                            panic("non-exhaustive match")
                                                        }
                                                    } else {
                                                        var t88 string = std_json_json_error(value, "invalid escape")
                                                        var t89 _goml_Result__string__string = _goml_Result__string__string{
                                                            _p0: t88,
                                                            _tag: 1,
                                                        }
                                                        return t89
                                                    }
                                                }
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                    var t61 *_goml_ref_int = value.index
                    var t62 int = _goml_Ref_isize_get(t61)
                    segment = t62
                    continue
                } else {
                    var t105 bool = byte_ < 32
                    if t105 {
                        var t106 string = std_json_json_error(value, "unescaped control character")
                        var t107 _goml_Result__string__string = _goml_Result__string__string{
                            _p0: t106,
                            _tag: 1,
                        }
                        return t107
                    } else {
                        var t108 *_goml_ref_int = value.index
                        var t109 *_goml_ref_int = value.index
                        var t110 int = _goml_Ref_isize_get(t109)
                        var t111 int = t110 + 1
                        _goml_Ref_isize_set(t108, t111)
                        continue
                    }
                }
            }
        } else {
            break Loop_loop0
        }
    }
    var t7 string = std_json_json_error(value, "unterminated string")
    var t8 _goml_Result__string__string = _goml_Result__string__string{
        _p0: t7,
        _tag: 1,
    }
    return t8
}

func std_json_parse_json_literal(value _pkg_std__json__JsonParser, expected string, result _pkg_std__json__Value) _pkg_Result___std__json__Value___string {
    var t0 bool = std_json_json_literal_matches(value, expected)
    if t0 {
        var t1 *_goml_ref_int = value.index
        var t2 *_goml_ref_int = value.index
        var t3 int
        var t9 int = ref_get__int(t2)
        t3 = t9
        var t4 int
        var t8 int = _goml_runtime_core_string_len(expected)
        t4 = t8
        var t5 int = t3 + t4
        ref_set__int(t1, t5)
        var t6 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p0: result,
            _tag: 0,
        }
        return t6
    } else {
        var t10 string
        var message string = "invalid literal"
        var t12 string = "" + message
        var t13 string = t12 + " at byte "
        var t14 *_goml_ref_int = value.index
        var t15 int = _goml_Ref_isize_get(t14)
        var t16 string = _goml_ToString_isize_to_string(t15)
        var t17 string = t13 + t16
        t10 = t17
        var t11 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p1: t10,
            _tag: 1,
        }
        return t11
    }
}

func std_json_parse_json_number(value _pkg_std__json__JsonParser) _pkg_Result___std__json__Value___string {
    var t0 _goml_Result__string__string = std_json_parse_json_number_text(value)
    var t1 string
    switch t0._tag {
    case 0:
        var t4 string = t0._p0
        t1 = t4
    case 1:
        var t5 string = t0._p0
        var t6 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
            _p1: t5,
            _tag: 1,
        }
        return t6
    default:
        panic("non-exhaustive match")
    }
    var t2 _pkg_std__json__Value = _pkg_std__json__Value_Number{
        _0: t1,
    }
    var t3 _pkg_Result___std__json__Value___string = _pkg_Result___std__json__Value___string{
        _p0: t2,
        _tag: 0,
    }
    return t3
}

func _goml_Ref_isize_set(self *_goml_ref_int, value int) struct{} {
    ref_set__int(self, value)
    return struct{}{}
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    var t1 bool = t0 < 0
    if t1 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        var t5 string = "-" + t4
        return t5
    } else {
        var t6 uint64 = uint64(int64(t0))
        var t7 string = decimal_string(t6)
        return t7
    }
}

func _goml_Vec_u8_new() *_goml_vec_uint8 {
    var t0 *_goml_vec_uint8 = vec_new__uint8()
    return t0
}

func std_text_StringBuilder_write_char(self _pkg_std__text__StringBuilder, value rune) struct{} {
    var t0 string
    var t2 string = char_to_string_1(value)
    t0 = t2
    std_text_StringBuilder_write_string(self, t0)
    return struct{}{}
}

func std_json_write_json_string(builder _pkg_std__text__StringBuilder, value string) struct{} {
    var value_2 rune = 34
    var t60 string = char_to_string(value_2)
    std_text_StringBuilder_write_string(builder, t60)
    var start int = 0
    var for_index int = 0
    var for_limit int
    var t59 int = _goml_runtime_core_string_len(value)
    for_limit = t59
    Loop_loop0:
    for {
        var t10 bool = for_index < for_limit
        if t10 {
            var for_item int = for_index
            var t11 int = for_index + 1
            for_index = t11
            var byte_ uint8
            var t58 uint8 = _goml_runtime_core_string_byte_get(value, for_item)
            byte_ = t58
            var t12 bool = byte_ == 34
            var t13 bool
            if t12 {
                t13 = true
            } else {
                var t57 bool = byte_ == 92
                t13 = t57
            }
            var t14 bool
            if t13 {
                t14 = true
            } else {
                var t56 bool = byte_ == 8
                t14 = t56
            }
            var t15 bool
            if t14 {
                t15 = true
            } else {
                var t55 bool = byte_ == 9
                t15 = t55
            }
            var t16 bool
            if t15 {
                t16 = true
            } else {
                var t54 bool = byte_ == 10
                t16 = t54
            }
            var t17 bool
            if t16 {
                t17 = true
            } else {
                var t53 bool = byte_ == 12
                t17 = t53
            }
            var t18 bool
            if t17 {
                t18 = true
            } else {
                var t52 bool = byte_ == 13
                t18 = t52
            }
            var t19 bool
            if t18 {
                t19 = true
            } else {
                var t51 bool = byte_ < 32
                t19 = t51
            }
            if t19 {
                var t20 bool = start < for_item
                if t20 {
                    var t48 string
                    var t50 string = string_byte_slice_1(value, start, for_item)
                    t48 = t50
                    std_text_StringBuilder_write_string(builder, t48)
                } else {}
                var t21 bool = byte_ == 34
                if t21 {
                    std_text_StringBuilder_write_string(builder, "\\\"")
                } else {
                    var t24 bool = byte_ == 92
                    if t24 {
                        std_text_StringBuilder_write_string(builder, "\\\\")
                    } else {
                        var t26 bool = byte_ == 8
                        if t26 {
                            std_text_StringBuilder_write_string(builder, "\\b")
                        } else {
                            var t28 bool = byte_ == 9
                            if t28 {
                                std_text_StringBuilder_write_string(builder, "\\t")
                            } else {
                                var t30 bool = byte_ == 10
                                if t30 {
                                    std_text_StringBuilder_write_string(builder, "\\n")
                                } else {
                                    var t32 bool = byte_ == 12
                                    if t32 {
                                        std_text_StringBuilder_write_string(builder, "\\f")
                                    } else {
                                        var t34 bool = byte_ == 13
                                        if t34 {
                                            std_text_StringBuilder_write_string(builder, "\\r")
                                        } else {
                                            std_text_StringBuilder_write_string(builder, "\\u00")
                                            var t36 uint8 = byte_ / 16
                                            var t37 rune
                                            var t46 int = int(uint8(t36))
                                            var t47 rune = string_get("0123456789abcdef", t46)
                                            t37 = t47
                                            var t44 string = char_to_string(t37)
                                            std_text_StringBuilder_write_string(builder, t44)
                                            var t38 uint8 = byte_ % 16
                                            var t39 rune
                                            var t42 int = int(uint8(t38))
                                            var t43 rune = string_get("0123456789abcdef", t42)
                                            t39 = t43
                                            var t40 string = char_to_string(t39)
                                            std_text_StringBuilder_write_string(builder, t40)
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
                var t22 int = for_item + 1
                start = t22
                continue
            } else {
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t9 int = _goml_runtime_core_string_len(value)
    t0 = t9
    var t1 bool = start < t0
    if t1 {
        var t4 int
        var t8 int = _goml_runtime_core_string_len(value)
        t4 = t8
        var t5 string
        var t7 string = string_byte_slice_1(value, start, t4)
        t5 = t7
        std_text_StringBuilder_write_string(builder, t5)
    } else {}
    var value_1 rune = 34
    var t2 string = char_to_string(value_1)
    std_text_StringBuilder_write_string(builder, t2)
    return struct{}{}
}

func std_text_StringBuilder_write_string(self _pkg_std__text__StringBuilder, value string) struct{} {
    var length int
    var t8 int = _goml_runtime_core_string_len(value)
    length = t8
    var t0 *_goml_vec_uint8 = self.values
    vec_reserve__uint8(t0, length)
    var for_index int = 0
    Loop_loop0:
    for {
        var t1 bool = for_index < length
        if t1 {
            var for_item int = for_index
            var t2 int = for_index + 1
            for_index = t2
            var t3 *_goml_vec_uint8 = self.values
            var t4 uint8
            var t6 uint8 = _goml_runtime_core_string_byte_get(value, for_item)
            t4 = t6
            vec_push__uint8(t3, t4)
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t1 string = t0._1
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t11 int = _goml_runtime_core_string_len(t1)
        t3 = t11
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_Tuple3_bool_char_int = string_decode_utf8_at(t1, index)
            var t6 bool = t5._0
            var t7 int = t5._2
            if t6 {
                var compound_old int = index
                var t8 int = compound_old + t7
                index = t8
                continue
            } else {
                var t10 _goml_Tuple2_bool_string = _goml_Tuple2_bool_string{
                    _0: false,
                    _1: "",
                }
                return t10
            }
        } else {
            break Loop_loop0
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_Tuple2_bool_string{
        _0: true,
        _1: t1,
    }
    return t2
}

func _goml_Vec_string_std_json_Value_new() *_goml_vec_Tuple2_string__pkg_std__json__Value {
    var t0 *_goml_vec_Tuple2_string__pkg_std__json__Value = vec_new__Tuple2_string__pkg_std__json__Value()
    return t0
}

func _goml_Vec_string_std_json_Value_push(self *_goml_vec_Tuple2_string__pkg_std__json__Value, elem _goml_Tuple2_string__pkg_std__json__Value) struct{} {
    vec_push__Tuple2_string__pkg_std__json__Value(self, elem)
    return struct{}{}
}

func _goml_Vec_std_json_Value_new() *_goml_vec__pkg_std__json__Value {
    var t0 *_goml_vec__pkg_std__json__Value = vec_new___pkg_std__json__Value()
    return t0
}

func string_byte_slice(self string, start int, end int) string {
    var t0 bool = string_is_char_boundary(self, start)
    var t1 bool
    if t0 {
        var t4 bool = string_is_char_boundary(self, end)
        t1 = t4
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_string_byte_slice(self, start, end)
        return t2
    } else {
        var t3 string = _goml_runtime_core_string_byte_slice(self, -1, -1)
        return t3
    }
}

func char_from_u32(value uint32) _goml_Option__char {
    var t0 bool = utf8_valid_scalar(value)
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        var t3 _goml_Option__char = _goml_Option__char(uint64(uint32(t2)) + 1)
        return t3
    } else {
        return _goml_Option__char(0)
    }
}

func std_json_parse_unicode_escape(value _pkg_std__json__JsonParser, builder _pkg_std__text__StringBuilder) _goml_Result__unit__string {
    var t0 _goml_Result__u32__string = std_json_parse_hex_quad(value)
    var t1 uint32
    switch t0._tag {
    case 0:
        var t83 uint32 = t0._p0
        t1 = t83
    case 1:
        var t84 string = t0._p1
        var t85 _goml_Result__unit__string = _goml_Result__unit__string{
            _p0: t84,
            _tag: 1,
        }
        return t85
    default:
        panic("non-exhaustive match")
    }
    var t2 bool = t1 >= 55296
    var t3 bool
    if t2 {
        var t82 bool = t1 <= 56319
        t3 = t82
    } else {
        t3 = false
    }
    if t3 {
        var t4 *_goml_ref_int = value.index
        var t5 int
        var t69 int = ref_get__int(t4)
        t5 = t69
        var t6 int = t5 + 2
        var t7 string = value.input
        var t8 int
        var t68 int = _goml_runtime_core_string_len(t7)
        t8 = t68
        var t9 bool = t6 > t8
        var t10 bool
        if t9 {
            t10 = true
        } else {
            var t61 string = value.input
            var t62 *_goml_ref_int = value.index
            var t63 int
            var t67 int = ref_get__int(t62)
            t63 = t67
            var t64 uint8
            var t66 uint8 = _goml_runtime_core_string_byte_get(t61, t63)
            t64 = t66
            var t65 bool = t64 != 92
            t10 = t65
        }
        var t11 bool
        if t10 {
            t11 = true
        } else {
            var t53 string = value.input
            var t54 *_goml_ref_int = value.index
            var t55 int
            var t60 int = ref_get__int(t54)
            t55 = t60
            var t56 int = t55 + 1
            var t57 uint8
            var t59 uint8 = _goml_runtime_core_string_byte_get(t53, t56)
            t57 = t59
            var t58 bool = t57 != 117
            t11 = t58
        }
        if t11 {
            var t12 string
            var message string = "missing low surrogate"
            var t14 string = "" + message
            var t15 string = t14 + " at byte "
            var t16 *_goml_ref_int = value.index
            var t17 int = _goml_Ref_isize_get(t16)
            var t18 string = _goml_ToString_isize_to_string(t17)
            var t19 string = t15 + t18
            t12 = t19
            var t13 _goml_Result__unit__string = _goml_Result__unit__string{
                _p0: t12,
                _tag: 1,
            }
            return t13
        } else {
            var t20 *_goml_ref_int = value.index
            var t21 *_goml_ref_int = value.index
            var t22 int
            var t52 int = ref_get__int(t21)
            t22 = t52
            var t23 int = t22 + 2
            ref_set__int(t20, t23)
            var t24 _goml_Result__u32__string = std_json_parse_hex_quad(value)
            var t25 uint32
            switch t24._tag {
            case 0:
                var t48 uint32 = t24._p0
                t25 = t48
            case 1:
                var t49 string = t24._p1
                var t50 _goml_Result__unit__string = _goml_Result__unit__string{
                    _p0: t49,
                    _tag: 1,
                }
                return t50
            default:
                panic("non-exhaustive match")
            }
            var t26 bool = t25 < 56320
            var t27 bool
            if t26 {
                t27 = true
            } else {
                var t47 bool = t25 > 57343
                t27 = t47
            }
            if t27 {
                var t28 string
                var message_1 string = "invalid low surrogate"
                var t30 string = "" + message_1
                var t31 string = t30 + " at byte "
                var t32 *_goml_ref_int = value.index
                var t33 int = _goml_Ref_isize_get(t32)
                var t34 string = _goml_ToString_isize_to_string(t33)
                var t35 string = t31 + t34
                t28 = t35
                var t29 _goml_Result__unit__string = _goml_Result__unit__string{
                    _p0: t28,
                    _tag: 1,
                }
                return t29
            } else {
                var t36 uint32 = t1 - 55296
                var t37 uint32 = t36 * 1024
                var t38 uint32 = 65536 + t37
                var t39 uint32 = t38 + t25
                var t40 uint32 = t39 - 56320
                var t41 _goml_Option__char = char_from_u32(t40)
                switch t41 != _goml_Option__char(0) {
                case false:
                    var t42 string = std_json_json_error(value, "invalid unicode codepoint")
                    var t43 _goml_Result__unit__string = _goml_Result__unit__string{
                        _p0: t42,
                        _tag: 1,
                    }
                    return t43
                case true:
                    var t44 rune = rune(uint64(t41) - 1)
                    std_text_StringBuilder_write_char(builder, t44)
                    var t46 _goml_Result__unit__string = _goml_Result__unit__string{
                        _tag: 0,
                    }
                    return t46
                default:
                    panic("non-exhaustive match")
                }
            }
        }
    } else {
        var t70 bool = t1 >= 56320
        var t71 bool
        if t70 {
            var t81 bool = t1 <= 57343
            t71 = t81
        } else {
            t71 = false
        }
        if t71 {
            var t72 string
            var message_2 string = "unexpected low surrogate"
            var t74 string = "" + message_2
            var t75 string = t74 + " at byte "
            var t76 *_goml_ref_int = value.index
            var t77 int = _goml_Ref_isize_get(t76)
            var t78 string = _goml_ToString_isize_to_string(t77)
            var t79 string = t75 + t78
            t72 = t79
            var t73 _goml_Result__unit__string = _goml_Result__unit__string{
                _p0: t72,
                _tag: 1,
            }
            return t73
        } else {
            var t80 _goml_Result__unit__string = std_json_write_codepoint(value, builder, t1)
            return t80
        }
    }
}

func std_json_json_literal_matches(value _pkg_std__json__JsonParser, expected string) bool {
    var t0 *_goml_ref_int = value.index
    var start int
    var t18 int = ref_get__int(t0)
    start = t18
    var t1 int
    var t17 int = _goml_runtime_core_string_len(expected)
    t1 = t17
    var t2 string = value.input
    var t3 int
    var t16 int = _goml_runtime_core_string_len(t2)
    t3 = t16
    var t4 int = t3 - start
    var t5 bool = t1 > t4
    if t5 {
        return false
    } else {}
    var for_index int = 0
    var for_limit int
    var t15 int = _goml_runtime_core_string_len(expected)
    for_limit = t15
    Loop_loop0:
    for {
        var t6 bool = for_index < for_limit
        if t6 {
            var for_item int = for_index
            var t7 int = for_index + 1
            for_index = t7
            var t8 string = value.input
            var t9 int = start + for_item
            var t10 uint8
            var t14 uint8 = _goml_runtime_core_string_byte_get(t8, t9)
            t10 = t14
            var t11 uint8
            var t13 uint8 = _goml_runtime_core_string_byte_get(expected, for_item)
            t11 = t13
            var t12 bool = t10 != t11
            if t12 {
                return false
            } else {
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    return true
}

func std_json_parse_json_number_text(value _pkg_std__json__JsonParser) _goml_Result__string__string {
    var t0 *_goml_ref_int = value.index
    var start int = _goml_Ref_isize_get(t0)
    var t1 string = value.input
    var t2 *_goml_ref_int = value.index
    var t3 int = _goml_Ref_isize_get(t2)
    var t4 uint8 = string_byte_get(t1, t3)
    var t5 bool = t4 == 45
    if t5 {
        var t136 *_goml_ref_int = value.index
        var t137 *_goml_ref_int = value.index
        var t138 int
        var t141 int = ref_get__int(t137)
        t138 = t141
        var t139 int = t138 + 1
        ref_set__int(t136, t139)
    } else {}
    var t6 *_goml_ref_int = value.index
    var t7 int = _goml_Ref_isize_get(t6)
    var t8 string = value.input
    var t9 int = string_byte_len(t8)
    var t10 bool = t7 >= t9
    if t10 {
        var t81 string
        var message string = "incomplete number"
        var t83 string = "" + message
        var t84 string = t83 + " at byte "
        var t85 *_goml_ref_int = value.index
        var t86 int = _goml_Ref_isize_get(t85)
        var t87 string = _goml_ToString_isize_to_string(t86)
        var t88 string = t84 + t87
        t81 = t88
        var t82 _goml_Result__string__string = _goml_Result__string__string{
            _p0: t81,
            _tag: 1,
        }
        return t82
    } else {
        var t89 string = value.input
        var t90 *_goml_ref_int = value.index
        var t91 int
        var t135 int = ref_get__int(t90)
        t91 = t135
        var t92 uint8
        var t134 uint8 = _goml_runtime_core_string_byte_get(t89, t91)
        t92 = t134
        var t93 bool = t92 == 48
        if t93 {
            var t94 *_goml_ref_int = value.index
            var t95 *_goml_ref_int = value.index
            var t96 int
            var t123 int = ref_get__int(t95)
            t96 = t123
            var t97 int = t96 + 1
            ref_set__int(t94, t97)
            var t98 *_goml_ref_int = value.index
            var t99 int
            var t121 int = ref_get__int(t98)
            t99 = t121
            var t100 string = value.input
            var t101 int
            var t120 int = _goml_runtime_core_string_len(t100)
            t101 = t120
            var t102 bool = t99 < t101
            var t103 bool
            if t102 {
                var t112 string = value.input
                var t113 *_goml_ref_int = value.index
                var t114 int
                var t119 int = ref_get__int(t113)
                t114 = t119
                var t115 uint8
                var t118 uint8 = _goml_runtime_core_string_byte_get(t112, t114)
                t115 = t118
                var t116 bool = t115 >= 48
                if t116 {
                    var t117 bool = t115 <= 57
                    t103 = t117
                } else {
                    t103 = false
                }
            } else {
                t103 = false
            }
            if t103 {
                var t104 string
                var message_1 string = "invalid leading zero"
                var t106 string = "" + message_1
                var t107 string = t106 + " at byte "
                var t108 *_goml_ref_int = value.index
                var t109 int = _goml_Ref_isize_get(t108)
                var t110 string = _goml_ToString_isize_to_string(t109)
                var t111 string = t107 + t110
                t104 = t111
                var t105 _goml_Result__string__string = _goml_Result__string__string{
                    _p0: t104,
                    _tag: 1,
                }
                return t105
            } else {}
        } else {
            var t124 bool = std_json_parse_digits(value)
            var t125 bool = !t124
            if t125 {
                var t126 string
                var message_2 string = "expected number"
                var t128 string = "" + message_2
                var t129 string = t128 + " at byte "
                var t130 *_goml_ref_int = value.index
                var t131 int = _goml_Ref_isize_get(t130)
                var t132 string = _goml_ToString_isize_to_string(t131)
                var t133 string = t129 + t132
                t126 = t133
                var t127 _goml_Result__string__string = _goml_Result__string__string{
                    _p0: t126,
                    _tag: 1,
                }
                return t127
            } else {}
        }
    }
    var t11 *_goml_ref_int = value.index
    var t12 int = _goml_Ref_isize_get(t11)
    var t13 string = value.input
    var t14 int = string_byte_len(t13)
    var t15 bool = t12 < t14
    var t16 bool
    if t15 {
        var t75 string = value.input
        var t76 *_goml_ref_int = value.index
        var t77 int = _goml_Ref_isize_get(t76)
        var t78 uint8
        var t80 uint8 = _goml_runtime_core_string_byte_get(t75, t77)
        t78 = t80
        var t79 bool = t78 == 46
        t16 = t79
    } else {
        t16 = false
    }
    if t16 {
        var t67 *_goml_ref_int = value.index
        var t68 *_goml_ref_int = value.index
        var t69 int = _goml_Ref_isize_get(t68)
        var t70 int = t69 + 1
        _goml_Ref_isize_set(t67, t70)
        var t71 bool = std_json_parse_digits(value)
        var t72 bool = !t71
        if t72 {
            var t73 string = std_json_json_error(value, "missing fraction digits")
            var t74 _goml_Result__string__string = _goml_Result__string__string{
                _p0: t73,
                _tag: 1,
            }
            return t74
        } else {}
    } else {}
    var t17 *_goml_ref_int = value.index
    var t18 int = _goml_Ref_isize_get(t17)
    var t19 string = value.input
    var t20 int = string_byte_len(t19)
    var t21 bool = t18 < t20
    var t22 bool
    if t21 {
        var t57 string = value.input
        var t58 *_goml_ref_int = value.index
        var t59 int = _goml_Ref_isize_get(t58)
        var t60 uint8 = string_byte_get(t57, t59)
        var t61 bool = t60 == 101
        if t61 {
            t22 = true
        } else {
            var t62 string = value.input
            var t63 *_goml_ref_int = value.index
            var t64 int = _goml_Ref_isize_get(t63)
            var t65 uint8 = string_byte_get(t62, t64)
            var t66 bool = t65 == 69
            t22 = t66
        }
    } else {
        t22 = false
    }
    if t22 {
        var t28 *_goml_ref_int = value.index
        var t29 *_goml_ref_int = value.index
        var t30 int = _goml_Ref_isize_get(t29)
        var t31 int = t30 + 1
        _goml_Ref_isize_set(t28, t31)
        var t32 *_goml_ref_int = value.index
        var t33 int = _goml_Ref_isize_get(t32)
        var t34 string = value.input
        var t35 int = string_byte_len(t34)
        var t36 bool = t33 < t35
        var t37 bool
        if t36 {
            var t47 string = value.input
            var t48 *_goml_ref_int = value.index
            var t49 int = _goml_Ref_isize_get(t48)
            var t50 uint8 = string_byte_get(t47, t49)
            var t51 bool = t50 == 43
            if t51 {
                t37 = true
            } else {
                var t52 string = value.input
                var t53 *_goml_ref_int = value.index
                var t54 int = _goml_Ref_isize_get(t53)
                var t55 uint8 = string_byte_get(t52, t54)
                var t56 bool = t55 == 45
                t37 = t56
            }
        } else {
            t37 = false
        }
        if t37 {
            var t42 *_goml_ref_int = value.index
            var t43 *_goml_ref_int = value.index
            var t44 int = _goml_Ref_isize_get(t43)
            var t45 int = t44 + 1
            _goml_Ref_isize_set(t42, t45)
        } else {}
        var t38 bool = std_json_parse_digits(value)
        var t39 bool = !t38
        if t39 {
            var t40 string = std_json_json_error(value, "missing exponent digits")
            var t41 _goml_Result__string__string = _goml_Result__string__string{
                _p0: t40,
                _tag: 1,
            }
            return t41
        } else {}
    } else {}
    var t23 string = value.input
    var t24 *_goml_ref_int = value.index
    var t25 int = _goml_Ref_isize_get(t24)
    var t26 string = string_byte_slice(t23, start, t25)
    var t27 _goml_Result__string__string = _goml_Result__string__string{
        _p0: t26,
        _tag: 0,
    }
    return t27
}

func signed_decimal_string(value int64) string {
    var t0 bool = value < 0
    if t0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        var t4 string = "-" + t3
        return t4
    } else {
        var t5 uint64 = uint64(int64(value))
        var t6 string = decimal_string(t5)
        return t6
    }
}

func char_to_string(self rune) string {
    var t0 uint32 = uint32(rune(self))
    var t1 bool = utf8_valid_scalar(t0)
    if t1 {
        var t2 string = _goml_runtime_core_char_to_string(self)
        return t2
    } else {
        _goml_runtime_core_string_get("", -1)
        return ""
    }
}

func string_decode_utf8_at(value string, index int) _goml_Tuple3_bool_char_int {
    var length int = string_byte_len(value)
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t94 bool = index >= length
        t1 = t94
    }
    if t1 {
        var t93 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
            _0: false,
            _1: 0,
            _2: 0,
        }
        return t93
    } else {}
    var t2 uint8 = string_byte_get(value, index)
    var first uint32 = uint32(uint8(t2))
    var t3 bool = first < 128
    if t3 {
        var width int = 1
        var t4 _goml_Option__char = __goml_builtin_char_from_uint32(first)
        switch t4 != _goml_Option__char(0) {
        case false:
            var t5 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
            return t5
        case true:
            var t6 rune = rune(uint64(t4) - 1)
            var t7 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                _0: true,
                _1: t6,
                _2: width,
            }
            return t7
        default:
            panic("non-exhaustive match")
        }
    } else {
        var t8 bool = first < 194
        if t8 {
            var t9 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                _0: false,
                _1: 0,
                _2: 0,
            }
            return t9
        } else {
            var t10 bool = first < 224
            if t10 {
                var t11 int = length - index
                var t12 bool = t11 < 2
                if t12 {
                    var t28 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                    return t28
                } else {}
                var t13 int = index + 1
                var t14 uint8
                var t27 uint8 = _goml_runtime_core_string_byte_get(value, t13)
                t14 = t27
                var second uint32 = uint32(uint8(t14))
                var t15 bool
                var t25 bool = second < 128
                if t25 {
                    t15 = true
                } else {
                    var t26 bool = second > 191
                    t15 = t26
                }
                if t15 {
                    var t16 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                    return t16
                } else {
                    var t17 uint32 = first & 31
                    var t18 uint32 = t17 << 6
                    var t19 uint32 = second & 63
                    var t20 uint32 = t18 | t19
                    var width_1 int = 2
                    var t21 _goml_Option__char = __goml_builtin_char_from_uint32(t20)
                    switch t21 != _goml_Option__char(0) {
                    case false:
                        var t22 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                        return t22
                    case true:
                        var t23 rune = rune(uint64(t21) - 1)
                        var t24 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: true,
                            _1: t23,
                            _2: width_1,
                        }
                        return t24
                    default:
                        panic("non-exhaustive match")
                    }
                }
            } else {
                var t29 bool = first < 240
                if t29 {
                    var t30 int = length - index
                    var t31 bool = t30 < 3
                    if t31 {
                        var t58 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: false,
                            _1: 0,
                            _2: 0,
                        }
                        return t58
                    } else {}
                    var t32 int = index + 1
                    var t33 uint8 = string_byte_get(value, t32)
                    var second_1 uint32 = uint32(uint8(t33))
                    var t34 int = index + 2
                    var t35 uint8 = string_byte_get(value, t34)
                    var third uint32 = uint32(uint8(t35))
                    var t36 bool = utf8_invalid_continuation(second_1)
                    var t37 bool
                    if t36 {
                        t37 = true
                    } else {
                        var t56 bool = third < 128
                        if t56 {
                            t37 = true
                        } else {
                            var t57 bool = third > 191
                            t37 = t57
                        }
                    }
                    var t38 bool
                    if t37 {
                        t38 = true
                    } else {
                        var t54 bool = first == 224
                        if t54 {
                            var t55 bool = second_1 < 160
                            t38 = t55
                        } else {
                            t38 = false
                        }
                    }
                    var t39 bool
                    if t38 {
                        t39 = true
                    } else {
                        var t52 bool = first == 237
                        if t52 {
                            var t53 bool = second_1 >= 160
                            t39 = t53
                        } else {
                            t39 = false
                        }
                    }
                    if t39 {
                        var t40 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: false,
                            _1: 0,
                            _2: 0,
                        }
                        return t40
                    } else {
                        var t41 uint32 = first & 15
                        var t42 uint32 = t41 << 12
                        var t43 uint32 = second_1 & 63
                        var t44 uint32 = t43 << 6
                        var t45 uint32 = t42 | t44
                        var t46 uint32 = third & 63
                        var t47 uint32 = t45 | t46
                        var width_2 int = 3
                        var t48 _goml_Option__char = __goml_builtin_char_from_uint32(t47)
                        switch t48 != _goml_Option__char(0) {
                        case false:
                            var t49 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t49
                        case true:
                            var t50 rune = rune(uint64(t48) - 1)
                            var t51 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                                _0: true,
                                _1: t50,
                                _2: width_2,
                            }
                            return t51
                        default:
                            panic("non-exhaustive match")
                        }
                    }
                } else {
                    var t59 bool = first < 245
                    if t59 {
                        var t60 int = length - index
                        var t61 bool = t60 < 4
                        if t61 {
                            var t91 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t91
                        } else {}
                        var t62 int = index + 1
                        var t63 uint8 = string_byte_get(value, t62)
                        var second_2 uint32 = uint32(uint8(t63))
                        var t64 int = index + 2
                        var t65 uint8 = string_byte_get(value, t64)
                        var third_1 uint32 = uint32(uint8(t65))
                        var t66 int = index + 3
                        var t67 uint8 = string_byte_get(value, t66)
                        var fourth uint32 = uint32(uint8(t67))
                        var t68 bool = utf8_invalid_continuation(second_2)
                        var t69 bool
                        if t68 {
                            t69 = true
                        } else {
                            var t90 bool = utf8_invalid_continuation(third_1)
                            t69 = t90
                        }
                        var t70 bool
                        if t69 {
                            t70 = true
                        } else {
                            var t89 bool = utf8_invalid_continuation(fourth)
                            t70 = t89
                        }
                        var t71 bool
                        if t70 {
                            t71 = true
                        } else {
                            var t87 bool = first == 240
                            if t87 {
                                var t88 bool = second_2 < 144
                                t71 = t88
                            } else {
                                t71 = false
                            }
                        }
                        var t72 bool
                        if t71 {
                            t72 = true
                        } else {
                            var t85 bool = first == 244
                            if t85 {
                                var t86 bool = second_2 > 143
                                t72 = t86
                            } else {
                                t72 = false
                            }
                        }
                        if t72 {
                            var t73 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t73
                        } else {
                            var t74 uint32 = first & 7
                            var t75 uint32 = t74 << 18
                            var t76 uint32 = second_2 & 63
                            var t77 uint32 = t76 << 12
                            var t78 uint32 = t75 | t77
                            var t79 uint32 = third_1 & 63
                            var t80 uint32 = t79 << 6
                            var t81 uint32 = t78 | t80
                            var t82 uint32 = fourth & 63
                            var t83 uint32 = t81 | t82
                            var t84 _goml_Tuple3_bool_char_int = utf8_valid_decode(t83, 4)
                            return t84
                        }
                    } else {
                        var t92 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                        return t92
                    }
                }
            }
        }
    }
}

func string_byte_slice_1(value string, start int, end int) string {
    var t0 bool = string_is_char_boundary(value, start)
    var t1 bool
    if t0 {
        var t4 bool = string_is_char_boundary(value, end)
        t1 = t4
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_string_byte_slice(value, start, end)
        return t2
    } else {
        var t3 string = _goml_runtime_core_string_byte_slice(value, -1, -1)
        return t3
    }
}

func __goml_builtin_char_from_uint32(value uint32) _goml_Option__char {
    var t0 bool
    var t4 bool = value <= 1114111
    if t4 {
        var t5 bool = value >= 55296
        var t6 bool
        if t5 {
            var t8 bool = value <= 57343
            t6 = t8
        } else {
            t6 = false
        }
        var t7 bool = !t6
        t0 = t7
    } else {
        t0 = false
    }
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        var t3 _goml_Option__char = _goml_Option__char(uint64(uint32(t2)) + 1)
        return t3
    } else {
        return _goml_Option__char(0)
    }
}

func std_json_parse_hex_quad(value _pkg_std__json__JsonParser) _goml_Result__u32__string {
    var t0 *_goml_ref_int = value.index
    var t1 int
    var t43 int = ref_get__int(t0)
    t1 = t43
    var t2 int = t1 + 4
    var t3 string = value.input
    var t4 int
    var t42 int = _goml_runtime_core_string_len(t3)
    t4 = t42
    var t5 bool = t2 > t4
    if t5 {
        var t6 string
        var message string = "incomplete unicode escape"
        var t8 string = "" + message
        var t9 string = t8 + " at byte "
        var t10 *_goml_ref_int = value.index
        var t11 int = _goml_Ref_isize_get(t10)
        var t12 string = _goml_ToString_isize_to_string(t11)
        var t13 string = t9 + t12
        t6 = t13
        var t7 _goml_Result__u32__string = _goml_Result__u32__string{
            _p1: t6,
            _tag: 1,
        }
        return t7
    } else {
        var result_source int = 0
        var result uint32 = uint32(int(result_source))
        var for_index int = 0
        var for_limit int = 4
        Loop_loop0:
        for {
            var t21 bool = for_index < for_limit
            if t21 {
                var for_item int = for_index
                var t22 int = for_index + 1
                for_index = t22
                var t23 string = value.input
                var t24 *_goml_ref_int = value.index
                var t25 int
                var t41 int = ref_get__int(t24)
                t25 = t41
                var t26 int = t25 + for_item
                var t27 uint8
                var t40 uint8 = _goml_runtime_core_string_byte_get(t23, t26)
                t27 = t40
                var t28 _goml_Option__u32 = std_json_hex_digit(t27)
                switch t28 != _goml_Option__u32(0) {
                case false:
                    var t29 string
                    var message_1 string = "invalid unicode escape"
                    var t31 string = "" + message_1
                    var t32 string = t31 + " at byte "
                    var t33 *_goml_ref_int = value.index
                    var t34 int = _goml_Ref_isize_get(t33)
                    var t35 string = _goml_ToString_isize_to_string(t34)
                    var t36 string = t32 + t35
                    t29 = t36
                    var t30 _goml_Result__u32__string = _goml_Result__u32__string{
                        _p1: t29,
                        _tag: 1,
                    }
                    return t30
                case true:
                    var t37 uint32 = uint32(uint64(t28) - 1)
                    var t38 uint32 = result * 16
                    var t39 uint32 = t38 + t37
                    result = t39
                    continue
                default:
                    panic("non-exhaustive match")
                }
            } else {
                break Loop_loop0
            }
        }
        var t14 *_goml_ref_int = value.index
        var t15 *_goml_ref_int = value.index
        var t16 int
        var t20 int = ref_get__int(t15)
        t16 = t20
        var t17 int = t16 + 4
        ref_set__int(t14, t17)
        var t18 _goml_Result__u32__string = _goml_Result__u32__string{
            _p0: result,
            _tag: 0,
        }
        return t18
    }
}

func std_json_write_codepoint(value _pkg_std__json__JsonParser, builder _pkg_std__text__StringBuilder, codepoint uint32) _goml_Result__unit__string {
    var t0 _goml_Option__char
    var t13 _goml_Option__char = __goml_builtin_char_from_uint32(codepoint)
    t0 = t13
    switch t0 != _goml_Option__char(0) {
    case false:
        var t1 string
        var message string = "invalid unicode codepoint"
        var t3 string = "" + message
        var t4 string = t3 + " at byte "
        var t5 *_goml_ref_int = value.index
        var t6 int = _goml_Ref_isize_get(t5)
        var t7 string = _goml_ToString_isize_to_string(t6)
        var t8 string = t4 + t7
        t1 = t8
        var t2 _goml_Result__unit__string = _goml_Result__unit__string{
            _p0: t1,
            _tag: 1,
        }
        return t2
    case true:
        var t9 rune = rune(uint64(t0) - 1)
        var t11 string = char_to_string(t9)
        std_text_StringBuilder_write_string(builder, t11)
        var t10 _goml_Result__unit__string = _goml_Result__unit__string{
            _tag: 0,
        }
        return t10
    default:
        panic("non-exhaustive match")
    }
}

func std_json_parse_digits(value _pkg_std__json__JsonParser) bool {
    var t0 *_goml_ref_int = value.index
    var start int
    var t27 int = ref_get__int(t0)
    start = t27
    Loop_loop0:
    for {
        var t5 *_goml_ref_int = value.index
        var t6 int
        var t26 int = ref_get__int(t5)
        t6 = t26
        var t7 string = value.input
        var t8 int
        var t25 int = _goml_runtime_core_string_len(t7)
        t8 = t25
        var t9 bool = t6 < t8
        var t10 bool
        if t9 {
            var t17 string = value.input
            var t18 *_goml_ref_int = value.index
            var t19 int
            var t24 int = ref_get__int(t18)
            t19 = t24
            var t20 uint8
            var t23 uint8 = _goml_runtime_core_string_byte_get(t17, t19)
            t20 = t23
            var t21 bool = t20 >= 48
            if t21 {
                var t22 bool = t20 <= 57
                t10 = t22
            } else {
                t10 = false
            }
        } else {
            t10 = false
        }
        if t10 {
            var t11 *_goml_ref_int = value.index
            var t12 *_goml_ref_int = value.index
            var t13 int
            var t16 int = ref_get__int(t12)
            t13 = t16
            var t14 int = t13 + 1
            ref_set__int(t11, t14)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 *_goml_ref_int = value.index
    var t2 int
    var t4 int = ref_get__int(t1)
    t2 = t4
    var t3 bool = t2 > start
    return t3
}

func decimal_string(value uint64) string {
    var t0 bool = value == 0
    if t0 {
        return "0"
    } else {}
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    Loop_loop0:
    for {
        var t16 bool = remaining > 0
        if t16 {
            var t17 uint64 = remaining % 10
            var t18 uint8 = uint8(uint64(t17))
            var t19 uint8 = t18 + 48
            vec_push__uint8(reversed, t19)
            var compound_old_1 uint64 = remaining
            var compound_value_1 uint64 = 10
            var t20 uint64 = compound_old_1 / compound_value_1
            remaining = t20
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int
    var t15 int = vec_len__uint8(reversed)
    t1 = t15
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int
        var t14 int = vec_len__uint8(reversed)
        t4 = t14
        var t5 bool = offset < t4
        if t5 {
            var t6 int
            var t13 int = vec_len__uint8(reversed)
            t6 = t13
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            var t10 int = compound_old + compound_value
            offset = t10
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t3 string = t2._1
    return t3
}

func char_to_string_1(value rune) string {
    var t0 uint32 = uint32(rune(value))
    var t1 bool
    var t4 bool = t0 <= 1114111
    if t4 {
        var t5 bool = t0 >= 55296
        var t6 bool
        if t5 {
            var t8 bool = t0 <= 57343
            t6 = t8
        } else {
            t6 = false
        }
        var t7 bool = !t6
        t1 = t7
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_char_to_string(value)
        return t2
    } else {
        _goml_runtime_core_string_get("", -1)
        return ""
    }
}

func string_get(self string, index int) rune {
    var t0 _goml_Tuple3_bool_char_int = string_decode_utf8_at(self, index)
    var t1 bool = t0._0
    var t2 rune = t0._1
    if t1 {
        return t2
    } else {
        var t3 rune = _goml_runtime_core_string_get("", -1)
        return t3
    }
}

func utf8_invalid_decode() _goml_Tuple3_bool_char_int {
    var t0 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
    return t0
}

func utf8_valid_decode(value uint32, width int) _goml_Tuple3_bool_char_int {
    var t1 rune
    var t3 bool = utf8_valid_scalar(value)
    Shared_commute_arm0:
    for {
        Shared_commute_arm1:
        for {
            if t3 {
                var t4 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
                var t5 rune = t4._1
                t1 = t5
                break Shared_commute_arm1
            } else {
                break Shared_commute_arm0
            }
        }
        var t2 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
            _0: true,
            _1: t1,
            _2: width,
        }
        return t2
    }
    var t0 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
    return t0
}

func utf8_invalid_continuation(value uint32) bool {
    var t0 bool = value < 128
    if t0 {
        return true
    } else {
        var t1 bool = value > 191
        return t1
    }
}

func string_is_char_boundary(value string, index int) bool {
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t9 int
        var t11 int = _goml_runtime_core_string_len(value)
        t9 = t11
        var t10 bool = index > t9
        t1 = t10
    }
    if t1 {
        return false
    } else {
        var t2 int
        var t8 int = _goml_runtime_core_string_len(value)
        t2 = t8
        var t3 bool = index == t2
        if t3 {
            return true
        } else {
            var t4 uint8
            var t7 uint8 = _goml_runtime_core_string_byte_get(value, index)
            t4 = t7
            var t5 uint8 = t4 & 192
            var t6 bool = t5 != 128
            return t6
        }
    }
}

func utf8_valid_scalar(value uint32) bool {
    var t0 bool = value <= 1114111
    if t0 {
        var t1 bool = value >= 55296
        var t2 bool
        if t1 {
            var t4 bool = value <= 57343
            t2 = t4
        } else {
            t2 = false
        }
        var t3 bool = !t2
        return t3
    } else {
        return false
    }
}

func std_json_hex_digit(value uint8) _goml_Option__u32 {
    var t0 bool = value >= 48
    var t1 bool
    if t0 {
        var t19 bool = value <= 57
        t1 = t19
    } else {
        t1 = false
    }
    if t1 {
        var t2 uint8 = value - 48
        var t3 uint32 = uint32(uint8(t2))
        var t4 _goml_Option__u32 = _goml_Option__u32(uint64(uint32(t3)) + 1)
        return t4
    } else {
        var t5 bool = value >= 65
        var t6 bool
        if t5 {
            var t18 bool = value <= 70
            t6 = t18
        } else {
            t6 = false
        }
        if t6 {
            var t7 uint8 = value - 65
            var t8 uint8 = t7 + 10
            var t9 uint32 = uint32(uint8(t8))
            var t10 _goml_Option__u32 = _goml_Option__u32(uint64(uint32(t9)) + 1)
            return t10
        } else {
            var t11 bool = value >= 97
            var t12 bool
            if t11 {
                var t17 bool = value <= 102
                t12 = t17
            } else {
                t12 = false
            }
            if t12 {
                var t13 uint8 = value - 97
                var t14 uint8 = t13 + 10
                var t15 uint32 = uint32(uint8(t14))
                var t16 _goml_Option__u32 = _goml_Option__u32(uint64(uint32(t15)) + 1)
                return t16
            } else {
                return _goml_Option__u32(0)
            }
        }
    }
}

func closure_std_json_parse_json_value_0_apply(env closure_env_std_json_parse_json_value_0, text string) _pkg_std__json__Value {
    var t0 _pkg_std__json__Value = _pkg_std__json__Value_String{
        _0: text,
    }
    return t0
}

func main() {
    main0()
}
