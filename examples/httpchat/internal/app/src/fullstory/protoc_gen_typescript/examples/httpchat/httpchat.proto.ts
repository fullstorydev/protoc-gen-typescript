// DO NOT EDIT -- generated from httpchat.proto

import * as protobuf from '@fullstorydev/protobuf/google/protobuf';

export namespace Chat {

  export const SendEndpoint = "/grpc/fullstory.protoc_gen_typescript.examples.httpchat.Chat/Send";

  /** Send a message. */
  export function Send(sender: (req: SendRequest, endpoint: string) => Promise<{}>, req: SendRequest): () => Promise<{}> {
    return () => sender(req, SendEndpoint);
  }

  export const FetchEndpoint = "/grpc/fullstory.protoc_gen_typescript.examples.httpchat.Chat/Fetch";

  /** Fetch recent messages. */
  export function Fetch(sender: (req: FetchRequest, endpoint: string) => Promise<FetchResponse>, req: FetchRequest): () => Promise<FetchResponse> {
    return () => sender(req, FetchEndpoint);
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
