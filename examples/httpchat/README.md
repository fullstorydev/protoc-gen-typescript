# httpchat

A simple chat server that illustrates gRPC-over-HTTP from TypeScript -> Go via XHR.

## Install

### Remote

```bash
go install github.com/fullstorydev/protoc-gen-typescript/examples/httpchat/...@latest
```

### Local

```bash
git clone https://github.com/fullstorydev/protoc-gen-typescript.git
cd protoc-gen-typescript/examples/httpchat
make
```

## Run

```bash
httpchat
```

### Test manually

```
> curl -sd '{"who":"me","what":"hi"}' -H "content-type: application/json" localhost:9000/grpc/fullstory.protoc_gen_typescript.examples.httpchat.Chat/Send
{}
> curl -sd '{}' -H "content-type: application/json" localhost:9000/grpc/fullstory.protoc_gen_typescript.examples.httpchat.Chat/Fetch | jq
{
  "serverTime": "2022-02-24T21:41:38.148679Z",
  "event": [
    {
      "who": "server",
      "what": "welcome",
      "when": "2022-02-24T21:41:26.023596Z"
    },
    {
      "who": "me",
      "what": "hi",
      "when": "2022-02-24T21:41:27.347062Z"
    }
  ]
}

> curl -sd '{}' -H "content-type: application/json" localhost:9000/grpc/fullstory.protoc_gen_typescript.examples.httpchat.Chat/Fetch | jq
{
  "serverTime": "2022-02-24T21:41:38.148679Z",
  "event": [
    {
      "who": "server",
      "what": "welcome",
      "when": "2022-02-24T21:41:26.023596Z"
    },
    {
      "who": "me",
      "what": "hi",
      "when": "2022-02-24T21:41:27.347062Z"
    }
  ]
}

> curl -sd '{"since":"2022-02-24T21:41:27Z"}' -H "content-type: application/json" localhost:9000/grpc/fullstory.protoc_gen_typescript.examples.httpchat.Chat/Fetch | jq
{
  "serverTime": "2022-02-24T21:42:57.453118Z",
  "event": [
    {
      "who": "me",
      "what": "hi",
      "when": "2022-02-24T21:41:27.347062Z"
    }
  ]
}
```


### HTTP app

Navigate to http://localhost:9000
