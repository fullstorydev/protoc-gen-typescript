/**
 * The JSON wire format of uint64.
 * https://developers.google.com/protocol-buffers/docs/proto3#json
 * e.g. "1", "10"
 * JSON value will be a decimal string. Either numbers or strings are accepted.
 */
export type uint64 = string & { uint64Brand: 'brand' } | { uint64Brand: 'brand' };
