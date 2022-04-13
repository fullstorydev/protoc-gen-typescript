// TODO: make this util method part of the npm lib?
// xhrPost makes gRPC requests via XHR JSON POST.
export function xhrPost<I = any, O = any>(): (req: I, endpoint: string) => Promise<O> {
    return (req, endpoint) => {
        return fetch(endpoint, {
            method: 'POST',
            body: JSON.stringify(req),
            headers: {'content-type': 'application/json'}
        }).then(rsp => rsp.json()).then(o => o as O);
    }
}
