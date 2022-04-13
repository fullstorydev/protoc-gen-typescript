import React from 'react';

interface NameBoxProps {
    value: string;
    onChange: (value: string) => void;
}

// Name box holds the user name.
const NameBox: React.FC<NameBoxProps> = ({value, onChange}) => {
    return (
        <div>
            <span>Name: </span>
            <input value={value} onChange={e => onChange(e.target.value)}/>
        </div>
    );
};

export default NameBox
