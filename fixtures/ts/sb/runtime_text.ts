import { Buffer, getU16, isStringValue, setU16 } from "./runtime_base.ts"

const _textEncoder = new TextEncoder();
const _textDecoderFatal = new TextDecoder("utf-8", { fatal: true });

export const textBytes = (value: string): Uint8Array => _textEncoder.encode(value);
export const textTypeError = (value: unknown): Error => new Error(`text value must be string: ${typeof value}`);

export const decodeTextStrict = (data: Uint8Array, kind: string): [string, Error | null] => {
    try {
        return [_textDecoderFatal.decode(data), null];
    } catch {
        return ["", new Error(`${kind} invalid utf-8`)];
    }
};

export const validateTextValue = (value: string): [Uint8Array, Error | null] => {
    if (!isStringValue(value)) return [new Uint8Array(0), textTypeError(value)];
    const bytes = textBytes(value);
    const [decoded, err] = decodeTextStrict(bytes, "text value");
    if (err !== null) return [new Uint8Array(0), err];
    if (decoded !== value) return [new Uint8Array(0), new Error("text value invalid utf-8")];
    if (bytes.byteLength > 0xFFFF) return [new Uint8Array(0), new Error(`text length exceeds u16 max: ${bytes.byteLength}`)];
    return [bytes, null];
};

export const textLength = (value: string): [number, Error | null] => {
    const [bytes, err] = validateTextValue(value);
    return [bytes.byteLength, err];
};

export const getText = (buf: Buffer): [string, Error | null] => {
    const [length, err] = getU16(buf);
    if (err !== null) return ["", err];
    if (length === 0) return ["", null];
    const [data, errData] = buf.read(length);
    if (errData !== null) return ["", new Error(`text body not enough data: ${buf.len} - ${length}`)];
    return decodeTextStrict(data, "text body");
};

export const setText = (buf: Buffer, value: string): Error | null => {
    const [bytes, err] = validateTextValue(value);
    if (err !== null) return err;
    const errLength = setU16(buf, bytes.byteLength);
    if (errLength !== null) return errLength;
    return buf.write(bytes);
};
