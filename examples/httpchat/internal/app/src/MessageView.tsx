import React from 'react'
import './MessageView.css'
import {Event} from "./fullstory/protoc_gen_typescript/examples/httpchat";
import {Timestamp} from "./google/protobuf";

interface MessageViewProps {
    messages: Event[];
}

// MessageView displays a log of chat messages.
const MessageView: React.FC<MessageViewProps> = ({messages}) => {
    return (
        <div>
            {messages.map(m =>
                <div className="message" key={`${m.when}`}>
                    <span className="when">{Timestamp.mustDate(m.when).toLocaleTimeString()} </span>
                    <span className="who">{m.who}: </span>
                    <span className="what">{m.what}</span>
                </div>)}
        </div>
    )
}

export default MessageView;
