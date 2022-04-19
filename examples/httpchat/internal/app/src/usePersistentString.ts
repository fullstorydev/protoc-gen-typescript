import {useEffect, useState} from "react";

export const usePersistentString = (key: string, initial: string): [string, (v: string) => void] => {
    const [value, setValue] = useState<string>(initial)

    const setPersistentValue = (v: string) => {
        if (!v) {
            v = initial;
        }
        localStorage.setItem(key, v)
        setValue(v)
    }

    useEffect(() => {
        const item = localStorage.getItem(key)
        if (!item) {
            setPersistentValue(initial)
        } else {
            setValue(item)
        }
    }, [key])

    return [value, setPersistentValue];
}
