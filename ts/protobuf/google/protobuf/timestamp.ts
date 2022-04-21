/**
 * The JSON wire format of a google.protobuf.Timestamp.
 *
 * https://developers.google.com/protocol-buffers/docs/proto3#json
 * Timestamp string e.g. "1972-01-01T10:00:20.021Z"
 *
 * Uses RFC 3339, where generated output will always be Z-normalized
 * and uses 0, 3, 6 or 9 fractional digits. Offsets other than "Z" are
 * also accepted.
 */
export type timestamp = string & { timestampBrand: 'brand' } | { timestampBrand: 'brand' };
