// DO NOT EDIT -- generated from gen_test.proto

import * as protobuf from '../../../../google/protobuf';

/** Service comment. */
export namespace Protoservice {

  export const DoEndpoint = "/grpc/fullstory.protoc_gen_typescript.plugin.testdata.Protoservice/Do";
  /**
   * Method comment.
   * Multiline method comment.
   * With trailing method comment.
   */
  export function Do(sender: (req: Protobuf, endpoint: string) => Promise<Protobuf>, req: Protobuf): { promise: () => Promise<Protobuf>, endpoint: string } {
    return {
      promise: () => sender(req, DoEndpoint),
      endpoint: DoEndpoint
    };
  }

  export const DoNotEndpoint = "/grpc/fullstory.protoc_gen_typescript.plugin.testdata.Protoservice/DoNot";
  export function DoNot(sender: (req: Protobuf, endpoint: string) => Promise<Protobuf>, req: Protobuf): { promise: () => Promise<Protobuf>, endpoint: string } {
    return {
      promise: () => sender(req, DoNotEndpoint),
      endpoint: DoNotEndpoint
    };
  }
}

/**
 * Deprecated service comment
 *
 * @deprecated
 */
export namespace DeprecatedProtoservice {

  export const DeprecatedEndpoint = "/grpc/fullstory.protoc_gen_typescript.plugin.testdata.DeprecatedProtoservice/Deprecated";
  /**
   * Deprecated method comment
   *
   * @deprecated
   */
  export function Deprecated(sender: (req: Protobuf, endpoint: string) => Promise<Protobuf>, req: Protobuf): { promise: () => Promise<Protobuf>, endpoint: string } {
    return {
      promise: () => sender(req, DeprecatedEndpoint),
      endpoint: DeprecatedEndpoint
    };
  }
}

/** @deprecated */
export namespace DeprecatedProtoservice2 {

  export const DeprecatedEndpoint = "/grpc/fullstory.protoc_gen_typescript.plugin.testdata.DeprecatedProtoservice2/Deprecated";
  /** @deprecated */
  export function Deprecated(sender: (req: Protobuf, endpoint: string) => Promise<Protobuf>, req: Protobuf): { promise: () => Promise<Protobuf>, endpoint: string } {
    return {
      promise: () => sender(req, DeprecatedEndpoint),
      endpoint: DeprecatedEndpoint
    };
  }
}

/** Enum comment. */
export enum ProtoEnum {
  /** Enum field comment. */
  UNKNOWN = 0,
  /** Trailing enum field comment. */
  FOO = 1,
  BAR = 2,
  /** @deprecated */
  BAZ = 3
}

/**
 * Enum comment
 *
 * @deprecated
 */
export enum DeprecatedEnum {
  DEPRECATED_UNKNOWN = 0,
  /** @deprecated */
  ONE = 1,
  /**
   * enum val comment
   *
   * @deprecated
   */
  TWO = 2
}

/**
 * Message comment.
 *
 * @deprecated
 */
export interface Protobuf {
  /** Field comment. */
  foo: ProtoEnum;
  /** Trailing field comment. */
  name: string;
  who: string;
  date: protobuf.timestamp | null;
  dur: protobuf.duration | null;
  /** @deprecated */
  obj: object | null;
  ooi32?: number | null;
  /** Comment on one-of field. */
  ooi64?: protobuf.int64 | null;
  oou32?: number | null;
  oou64?: protobuf.uint64 | null;
  oof32?: number | null;
  oof64?: number | null;
  ooPrimitive?: number;
  /**
   * This one is not used anymore
   *
   * @deprecated
   */
  deprecatedFld?: number;
  bytes: string | null;
  strVal: string | null;
  boo: boolean | null;
  i32: number;
  i64: protobuf.int64;
  u32: number;
  u64: protobuf.uint64;
  si32: number;
  si64: protobuf.int64;
  f32: number;
  f64: protobuf.uint64;
  sf32: number;
  sf64: protobuf.int64;
  i32Array: number[];
  i64Array: protobuf.int64[];
  u32Array: number[];
  u64Array: protobuf.uint64[];
  i32ToStringMap: { [key: string]: string };
  i64ToStringMap: { [key: string]: string };
  u32ToStringMap: { [key: string]: string };
  u64ToStringMap: { [key: string]: string };
  stringToI32Map: { [key: string]: number };
  stringToI64Map: { [key: string]: protobuf.int64 };
  stringToU32Map: { [key: string]: number };
  stringToU64Map: { [key: string]: protobuf.uint64 };
  list: unknown[] | null;
  val: unknown | null;
  any: object | null;
  messageArray: Protobuf[];
}

/**
 * Message comment.
 *
 * @deprecated
 */
export namespace Protobuf {
  /** One-of comment. */
  export enum num {
    ooi32 = 5,
    /** Comment on one-of field. */
    ooi64 = 6,
    oou32 = 7,
    oou64 = 8,
    oof32 = 9,
    oof64 = 10,
    ooPrimitive = 36,
    /**
     * This one is not used anymore
     *
     * @deprecated
     */
    deprecatedFld = 38
  }

  /** One-of comment. */
  export function num_oneof(m: Protobuf): [num, number | protobuf.int64 | protobuf.uint64 | null] {
    if (m.ooi32 != null) { return [num.ooi32, m.ooi32] }
    if (m.ooi64 != null) { return [num.ooi64, m.ooi64] }
    if (m.oou32 != null) { return [num.oou32, m.oou32] }
    if (m.oou64 != null) { return [num.oou64, m.oou64] }
    if (m.oof32 != null) { return [num.oof32, m.oof32] }
    if (m.oof64 != null) { return [num.oof64, m.oof64] }
    if (m.ooPrimitive != null) { return [num.ooPrimitive, m.ooPrimitive] }
    if (m.deprecatedFld != null) { return [num.deprecatedFld, m.deprecatedFld] }
    return [0, null];
  }
}

/** Message comment */
export interface Outer {
  /** Field comment */
  sameLevelField: Outer.Nested | null;
  nextLevelField: Outer.Nested.NestedTwice | null;
  nestedTestFld: number;
  enumField: Outer.NestedEnum;
  /** Field comment */
  veryNestedEnumField: Outer.Nested.NestedTwice.NestedEnum;
  stringEnumMap: { [key: string]: Outer.Nested.NestedTwice.NestedEnum };
  stringMsgMap: { [key: string]: OuterForOneOf };
}

/** Message comment */
export namespace Outer {
  export interface Nested {
    sameLevelField: Outer.Nested | null;
    /**
     * Field comment
     * Multi line
     */
    veryNestedEnumField: Outer.Nested.NestedTwice.NestedEnum;
    nestedTestFld: number;
  }

  export namespace Nested {
    /**
     * Message comment
     * Multi line!
     */
    export interface NestedTwice {
      differentLevelFld: Outer.NestedEnum;
      nestedTestFld: number;
    }

    /**
     * Message comment
     * Multi line!
     */
    export namespace NestedTwice {
      /** Nested enum comment */
      export enum NestedEnum {
        FOO = 0,
        /** Nested enum val comment */
        BAR = 1,
        BAZ = 2
      }
    }
  }

  export enum NestedEnum {
    /** Nested enum val comment */
    FOO = 0,
    BAR = 1,
    /**
     * Nested enum val comment
     * Multi line!
     */
    BAZ = 2
  }
}

export interface OuterForOneOf {
  fld: number;
}

export namespace OuterForOneOf {
  export interface NestedWithOneOf {
    /** Nested oneof field comment */
    int32OneofFld?: number;
    int64OneofFld?: protobuf.int64;
    foo?: Outer.NestedEnum;
  }

  export namespace NestedWithOneOf {
    /** Nested oneof comment */
    export enum num {
      /** Nested oneof field comment */
      int32OneofFld = 4,
      int64OneofFld = 5,
      foo = 6
    }

    /** Nested oneof comment */
    export function num_oneof(m: NestedWithOneOf): [num, Outer.NestedEnum | number | protobuf.int64 | null] {
      if (m.int32OneofFld != null) { return [num.int32OneofFld, m.int32OneofFld] }
      if (m.int64OneofFld != null) { return [num.int64OneofFld, m.int64OneofFld] }
      if (m.foo != null) { return [num.foo, m.foo] }
      return [0, null];
    }
  }
}
