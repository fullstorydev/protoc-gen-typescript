import { int64 } from "./google/protobuf";

export namespace Int64 {
  export const nil = '' as int64
  export const zero = '0' as int64

  // TODO: tighten this up to specify max digits?
  const reFmt = /^-?\d+$/

  // Convert an integral number into an int64 (any fraction is truncated).
  export function fromNumber(val: number): int64 {
    if (val === 0) {
      return '0' as int64
    }
    if (!val) {
      return '' as int64
    }
    if (val < -9223372036854776000) {
      return '-9223372036854775808' as int64
    }
    if (val > 9223372036854775000) {
      return '9223372036854775807' as int64
    }
    val = Math.trunc(val)
    return val.toString() as int64
  }

  // Parse a int64 string into an integral number. The returned valuemay lose precision,
  // since a float cannot precisely hold the entire range of int64. Returns NaN if the
  // input cannot be parsed.
  export function toNumber(val: int64 | null | undefined): number {
    if (!val) {
      return 0
    }
    // Must accept numeric literals in the wire format.
    if (typeof val as any === 'number') {
      val = fromNumber(val as any as number)
    }
    let v = val as string
    if (!v.match(reFmt)) {
      return NaN
    }
    return parseInt(v, 10)
  }
}
