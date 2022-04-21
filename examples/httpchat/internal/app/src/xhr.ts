import { xhrPostWithPrefix } from "@fullstorydev/protobuf";

export function xhrPost<I = any, O = any>(): (req: I, endpoint: string) => Promise<O> {
  return xhrPostWithPrefix("/grpc")
}
