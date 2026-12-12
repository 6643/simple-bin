import { Buffer, StateU16, StateU24, StateU8, StateZero, bitmapSize, errU, resultU, setU8, getU8 } from "./runtime_base.ts"
import type { Err } from "./runtime_base.ts"
import { decodeBitmap, encodeBitmap } from "./runtime_header.ts"
import { getBin, setBin } from "./runtime_bin.ts"
import { getText, setText } from "./runtime_text.ts"

export const listCountState = (count: number): [number, Error | null] => {
    if (count < 0) return [0, new Error(`negative list count: ${count}`)];
    if (count === 0) return [StateZero, null];
    if (count <= 0xFF) return [StateU8, null];
    return [0, new Error(`list count exceeds u8 max: ${count}`)];
};

export const getListCount = (buf: Buffer, state: number): [number, Error | null] => {
    switch (state) {
    case StateZero:
        return [0, null];
    case StateU8: {
        const [v, err] = getU8(buf);
        if (err !== null) return [0, err];
        if (v === 0) return [0, new Error(`list count state ${state} encoded zero count`)];
        return [v, null];
    }
    case StateU16:
    case StateU24:
        return [0, new Error(`list count state ${state} is illegal`)];
    default:
        return [0, new Error(`invalid list count state: ${state}`)];
    }
};
export const setListCount = (buf: Buffer, state: number, count: number): Error | null => {
    const [canonical, err] = listCountState(count);
    if (err !== null) return err;
    if (state !== canonical) return new Error(`list count state ${state} is not canonical for count ${count}`);
    switch (state) {
    case StateZero:
        return null;
    case StateU8:
        return setU8(buf, count);
    default:
        return new Error(`invalid list count state: ${state}`);
    }
};

export const getBoolList = (buf: Buffer, state: number): [boolean[], Error | null] => {
    const [count, err] = getListCount(buf, state);
    if (err !== null) return [[], err];
    const size = bitmapSize(count);
    const [data, err2] = buf.read(size);
    if (err2 !== null) return [[], new Error(`bool list bitmap not enough data: ${buf.len} - ${size}`)];
    return decodeBitmap(data, count);
};
export const setBoolList = (buf: Buffer, state: number, v: boolean[]): Error | null => {
    const [canonical, err] = listCountState(v.length);
    if (err !== null) return err;
    if (state !== canonical) return new Error(`bool list state ${state} is not canonical for count ${v.length}`);
    const err2 = setListCount(buf, state, v.length);
    if (err2 !== null || v.length === 0) return err2;
    return buf.write(encodeBitmap(v));
};

export const getDefaultList = <T>(
    buf: Buffer,
    state: number,
    defaultItem: () => T,
    getItem: (buf: Buffer) => [T, Err | null],
): [T[], Err] => {
    const [count, err] = getListCount(buf, state);
    if (err !== null) return [[], err];
    const size = bitmapSize(count);
    const [bitmap, err2] = buf.read(size);
    if (err2 !== null) return [[], new Error(`bitmap list not enough data: ${buf.len} - ${size}`)];
    const [bits, err3] = decodeBitmap(bitmap, count);
    if (err3 !== null) return [[], err3];
    const list = new Array<T>(count);
    for (let i = 0; i < count; i++) {
        if (!bits[i]) {
            list[i] = defaultItem();
            continue;
        }
        const [item, err4] = getItem(buf);
        if (err4 !== undefined && err4 !== null) return [[], new Error(`bitmap list[${i}]: ${err4.message}`)];
        list[i] = item;
    }
    return [list, undefined];
};
export const getZeroList = <T>(
    buf: Buffer,
    state: number,
    zeroValue: T,
    getItem: (buf: Buffer) => [T, Error | null],
): [T[], Err] => getDefaultList(buf, state, () => zeroValue, (next) => resultU(...getItem(next)));
export const setDefaultList = <T>(
    buf: Buffer,
    state: number,
    v: T[],
    isDefault: (item: T) => boolean,
    setItem: (buf: Buffer, item: T) => Err | null,
): Err => {
    const [canonical, err] = listCountState(v.length);
    if (err !== null) return err;
    if (state !== canonical) return new Error(`bitmap list state ${state} is not canonical for count ${v.length}`);
    const err2 = setListCount(buf, state, v.length);
    if (err2 !== null) return err2;
    if (v.length === 0) return undefined;
    const bits = v.map(item => !isDefault(item));
    const err3 = buf.write(encodeBitmap(bits));
    if (err3 !== null) return err3;
    for (let i = 0; i < v.length; i++) {
        if (!bits[i]) continue;
        const err4 = setItem(buf, v[i]);
        if (err4 !== undefined && err4 !== null) return new Error(`bitmap list[${i}]: ${err4.message}`);
    }
    return undefined;
};
export const setZeroList = <T>(
    buf: Buffer,
    state: number,
    v: T[],
    zeroValue: T,
    setItem: (buf: Buffer, item: T) => Error | null,
): Err => setDefaultList(buf, state, v, (item) => item === zeroValue, (next, item) => errU(setItem(next, item)));

export const getTextList = (buf: Buffer, state: number): [string[], Error | null] => {
    const [count, err] = getListCount(buf, state);
    if (err !== null) return [[], err];
    const list = new Array<string>(count);
    for (let i = 0; i < count; i++) {
        const [item, itemErr] = getText(buf);
        if (itemErr !== null) return [[], new Error(`text list[${i}]: ${itemErr.message}`)];
        list[i] = item;
    }
    return [list, null];
};
export const setTextList = (buf: Buffer, state: number, v: Array<string | null>): Error | null => {
    const [canonical, err] = listCountState(v.length);
    if (err !== null) return err;
    if (state !== canonical) return new Error(`text list state ${state} is not canonical for count ${v.length}`);
    const err2 = setListCount(buf, state, v.length);
    if (err2 !== null) return err2;
    for (let i = 0; i < v.length; i++) {
        const itemErr = setText(buf, v[i] ?? "");
        if (itemErr !== null) return new Error(`text list[${i}]: ${itemErr.message}`);
    }
    return null;
};

export const getBinList = (buf: Buffer, state: number): [Uint8Array[], Error | null] => {
    const [count, err] = getListCount(buf, state);
    if (err !== null) return [[], err];
    const list = new Array<Uint8Array>(count);
    for (let i = 0; i < count; i++) {
        const [item, itemErr] = getBin(buf);
        if (itemErr !== null) return [[], new Error(`bin list[${i}]: ${itemErr.message}`)];
        list[i] = item;
    }
    return [list, null];
};
export const setBinList = (buf: Buffer, state: number, v: Array<Uint8Array | null>): Error | null => {
    const [canonical, err] = listCountState(v.length);
    if (err !== null) return err;
    if (state !== canonical) return new Error(`bin list state ${state} is not canonical for count ${v.length}`);
    const err2 = setListCount(buf, state, v.length);
    if (err2 !== null) return err2;
    for (let i = 0; i < v.length; i++) {
        const itemErr = setBin(buf, v[i] ?? new Uint8Array());
        if (itemErr !== null) return new Error(`bin list[${i}]: ${itemErr.message}`);
    }
    return null;
};

export const getNullableList = <T>(
    buf: Buffer,
    state: number,
    getItem: (buf: Buffer) => [T, Err | null],
): [Array<T | null>, Err] => {
    const [count, err] = getListCount(buf, state);
    if (err !== null) return [[], err];
    if (count === 0) return [[], undefined];
    const size = bitmapSize(count);
    const [bitmap, bitmapErr] = buf.read(size);
    if (bitmapErr !== null) return [[], new Error(`nullable list bitmap not enough data: ${buf.len} - ${size}`)];
    const [bits, paddingErr] = decodeBitmap(bitmap, count);
    if (paddingErr !== null) return [[], paddingErr];
    const values: Array<T | null> = new Array(count);
    for (let index = 0; index < count; index++) {
        if (bits[index]) {
            values[index] = null;
            continue;
        }
        const [item, itemErr] = getItem(buf);
        if (itemErr !== undefined && itemErr !== null) return [[], new Error(`nullable list[${index}]: ${itemErr.message}`)];
        values[index] = item;
    }
    return [values, undefined];
};

export const setNullableList = <T>(
    buf: Buffer,
    state: number,
    values: Array<T | null>,
    setItem: (buf: Buffer, item: T) => Err | null,
): Err => {
    const [canonical, err] = listCountState(values.length);
    if (err !== null) return err;
    if (state !== canonical) return new Error(`nullable list state ${state} is not canonical for count ${values.length}`);
    const countErr = setListCount(buf, state, values.length);
    if (countErr !== null || values.length === 0) return countErr === null ? undefined : countErr;
    const bits = values.map(item => item === null);
    const bitmapErr = buf.write(encodeBitmap(bits));
    if (bitmapErr !== null) return bitmapErr;
    for (let index = 0; index < values.length; index++) {
        if (bits[index]) continue;
        const itemErr = setItem(buf, values[index] as T);
        if (itemErr !== undefined && itemErr !== null) return new Error(`nullable list[${index}]: ${itemErr.message}`);
    }
    return undefined;
};
