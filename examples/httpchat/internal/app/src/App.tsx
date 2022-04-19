import React, {useEffect, useRef, useState} from 'react';
import {Chat, Event} from "./fullstory/protoc_gen_typescript/examples/httpchat";
import {Timestamp} from "./google/protobuf";

import InputBox from './InputBox'
import MessageView from './MessageView'
import NameBox from "./NameBox";
import {xhrPost} from "./xhr";
import {usePersistentString} from "./usePersistentString";

const USER = "Chat User" // TODO: UI to change your name.
const POLL_INTERVAL = 5000

function App() {
    const [who, setWho] = usePersistentString("chatuser", USER)
    const [message, setMessage] = useState<string>("")
    const [messages, setMessages] = useState<Event[]>([])

    const lastFetch = useRef<Date | null>(null)
    const fetchNewMessages = async function () {
        const rsp = await Chat.Fetch(xhrPost(), {since: Timestamp.fromDate(lastFetch.current)})()
        lastFetch.current = Timestamp.toDate(rsp.serverTime)
        setMessages(m => [...m, ...rsp.event])
    }

    useEffect(() => {
        let timeoutId: ReturnType<typeof setTimeout>;

        const cb = () => {
            fetchNewMessages().catch(e => console.log(e)).finally(() => {
                timeoutId = setTimeout(cb, POLL_INTERVAL)
            })
        }
        cb()

        return () => clearTimeout(timeoutId)
    }, [])

    let sendMessage = () => {
        // Send a message, then immediately poll the server so we can render the message we sent.
        Chat.Send(xhrPost(), {who, what: message})().then(fetchNewMessages)
    }

    return (
        <div>
            <NameBox value={who} onChange={setWho}/>
            <hr/>
            <MessageView messages={messages}/>
            <hr/>
            <InputBox value={message} onChange={setMessage} onSubmit={sendMessage}/>
        </div>
    );
}

export default App;
