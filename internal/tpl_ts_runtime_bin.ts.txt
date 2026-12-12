import { Buffer, getU16, setU16 } from "./runtime_base.ts"

export const binLength = (value: Uint8Array): [number, Error | null] => {
    if (!(value instanceof Uint8Array)) return [0, new Error("value is not Uint8Array")];
    if (value.byteLength > 0xFFFF) return [0, new Error(`bin length exceeds u16 max: ${value.byteLength}`)];
    return [value.byteLength, null];
};

export const getBin = (buf: Buffer): [Uint8Array, Error | null] => {
    const [length, err] = getU16(buf);
    if (err !== null) return [new Uint8Array(0), err];
    if (length === 0) return [new Uint8Array(0), null];
    const [data, errData] = buf.read(length);
    if (errData !== null) return [new Uint8Array(0), new Error(`bin body not enough data: ${buf.len} - ${length}`)];
    return [new Uint8Array(data), null];
};

export const setBin = (buf: Buffer, value: Uint8Array): Error | null => {
    const [length, err] = binLength(value);
    if (err !== null) return err;
    const errLength = setU16(buf, length);
    if (errLength !== null) return errLength;
    return buf.write(value);
};

export const sizeBin = (value: Uint8Array): [number, Error | null] => {
    const [length, err] = binLength(value);
    return err === null ? [2 + length, null] : [0, err];
};
