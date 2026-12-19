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

func _goml_runtime_std_env_args() *_goml_vec_string {
    return &_goml_vec_string{
        items: _goml_os.Args,
    }
}

func _goml_runtime_std_io_println(value string) struct{} {
    _goml_os.Stdout.WriteString(value + "\n")
    return struct{}{}
}

type _goml_vec_string struct {
    items []string
}

func vec_len__string(vec *_goml_vec_string) int {
    return int(len(vec.items))
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_vec_uint8 struct {
    items []uint8
}

type _goml_vec_int struct {
    items []int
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

type _goml_ref_int struct {
    value int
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

type _pkg_std__env__VarError struct {
    details _pkg_std__io__ErrorDetails
}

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

type _goml_Option__tuple_isize_and_isize struct {
    _p0 _goml_Tuple2_int_int
    _tag uint8
}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _pkg_Option___std__utf8__Utf8Error struct {
    _p0 _pkg_std__utf8__Utf8Error
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

type _pkg_Result___isize___std__io__TransferError interface {
    is_pkg_Result___isize___std__io__TransferError()
}

type _goml_Ok struct {
    _0 int
}

func (_ _goml_Ok) is_pkg_Result___isize___std__io__TransferError() {}

type _goml_Err struct {
    _0 _pkg_std__io__TransferError
}

func (_ _goml_Err) is_pkg_Result___isize___std__io__TransferError() {}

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

func main0() struct{} {
    var t0 *_goml_vec_string
    var t8 *_goml_vec_string = std_internal_host_args()
    t0 = t8
    var t1 int
    var t7 int = vec_len__string(t0)
    t1 = t7
    var t2 bool = t1 > 0
    var t3 string
    var t6 string = _goml_runtime_core_bool_to_string(t2)
    t3 = t6
    var t4 string = _goml_ToString_string_to_string(t3)
    std_internal_host_println(t4)
    return struct{}{}
}

func std_internal_host_println(value string) struct{} {
    _goml_runtime_std_io_println(value)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func std_internal_host_args() *_goml_vec_string {
    var t0 *_goml_vec_string = _goml_runtime_std_env_args()
    return t0
}

func main() {
    main0()
}
