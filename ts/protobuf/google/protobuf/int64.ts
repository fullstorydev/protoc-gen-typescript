/**
 * The JSON wire format of int64 and fixed64.
 * https://developers.google.com/protocol-buffers/docs/proto3#json
 * e.g. "1", "-10"
 * JSON value will be a decimal string. Either numbers or strings are accepted.
 */
export type int64 = string & { int64Brand: 'brand' } | { int64Brand: 'brand' };
