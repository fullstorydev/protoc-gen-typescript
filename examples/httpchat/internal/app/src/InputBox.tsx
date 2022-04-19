import React from 'react';

interface InputBoxProps {
    value: string;
    onChange: (value: string) => void;
    onSubmit: () => void;
}

// Input box captures text input.
const InputBox: React.FC<InputBoxProps> = ({value, onChange, onSubmit}) => {
    return (
        <form onSubmit={e => {
            e.preventDefault()
            onSubmit()
            onChange("")
        }}>
            <input value={value} onChange={e => onChange(e.target.value)}/>
            <button type="submit" disabled={value === ""}>Send</button>
        </form>
    );
};

export default InputBox
