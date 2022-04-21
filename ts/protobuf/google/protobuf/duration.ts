/**
 * The JSON wire format of a google.protobuf.Duration.
 *
 * https://developers.google.com/protocol-buffers/docs/proto3#json
 * Duration string e.g. "1.000340012s", "1s".
 *
 * Generated output always contains 0, 3, 6, or 9 fractional digits, depending on required precision,
 * followed by the suffix "s". Accepted are any fractional digits (also none) as long as they fit into
 * nano-seconds precision and the suffix "s" is required.
 */
export type duration = string & { durationBrand: 'brand' } | { durationBrand: 'brand' };
