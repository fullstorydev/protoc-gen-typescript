// DO NOT EDIT -- generated from httpchat.proto

import * as protobuf from '../../../../google/protobuf';

export namespace Chat {

  export const SendEndpoint = "/grpc/fullstory.protoc_gen_typescript.examples.httpchat.Chat/Send";
  export function Send(sender: (req: SendRequest, endpoint: string) => Promise<{}>, req: SendRequest): { promise: () => Promise<{}>, endpoint: string } {
    return {
      promise: () => sender(req, SendEndpoint),
      endpoint: SendEndpoint
    };
  }

  export const FetchEndpoint = "/grpc/fullstory.protoc_gen_typescript.examples.httpchat.Chat/Fetch";
  /** Chat joins the chat room and sends chat messages. */
  export function Fetch(sender: (req: FetchRequest, endpoint: string) => Promise<FetchResponse>, req: FetchRequest): { promise: () => Promise<FetchResponse>, endpoint: string } {
    return {
      promise: () => sender(req, FetchEndpoint),
      endpoint: FetchEndpoint
    };
  }
}

export interface SendRequest {
  who: string;
  what: string;
}

export interface FetchRequest {
  since: protobuf.timestamp | null;
}

export interface FetchResponse {
  serverTime: protobuf.timestamp | null;
  event: Event[];
}

export interface Event {
  who: string;
  what: string;
  when: protobuf.timestamp | null;
}
