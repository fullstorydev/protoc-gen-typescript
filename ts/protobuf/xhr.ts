// xhrPost makes gRPC requests via XHR JSON POST from a browser.
export function xhrPost<I = any, O = any>(): (req: I, endpoint: string) => Promise<O> {
  return (req, endpoint) => {
    return fetch(endpoint, {
      method: 'POST',
      body: JSON.stringify(req),
      headers: { 'content-type': 'application/json' }
    }).then(rsp => rsp.json()).then(o => o as O);
  }
}

export function xhrPostWithPrefix<I = any, O = any>(prefix: string): (req: I, endpoint: string) => Promise<O> {
  return (req, endpoint) => {
    return fetch(prefix + endpoint, {
      method: 'POST',
      body: JSON.stringify(req),
      headers: { 'content-type': 'application/json' }
    }).then(rsp => rsp.json()).then(o => o as O);
  }
}
