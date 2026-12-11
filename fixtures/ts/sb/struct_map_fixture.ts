import * as rt from "./runtime_core.ts"
import * as rm from "./runtime_meta.ts"
import { DefaultSimOperator, IsAssignableSimOperator, IsDefaultSimOperator, IsSimOperator, NormalizeSimOperator, SimOperator, eqSimOperatorValue, getSimOperatorListBody, setSimOperatorListBody } from "./enum.ts"
import type { SimInfo } from "./struct_sim_info.ts"
import { eqSimInfo, getSimInfoListBody, isZeroSimInfo, newSimInfo, readSimInfo, setSimInfo, setSimInfoListBody, validateSimInfo } from "./struct_sim_info.ts"

export interface MapFixture extends rt.Serializable, rt.Deserializable {
    values: Map<string, number>;
    byStatus: Map<SimOperator, string>;
    nested: Map<string, Map<number, string>[]>;
    objects: Map<string, SimInfo>;
    binaries: Map<string, Uint8Array>;
    operators: Map<string, SimOperator>;
}

const mapFixtureHeaderWidths = [2, 2, 2, 2, 2, 2] as const;

const mapFixtureMeta = rm.defineStruct<MapFixture>({
    name: "MapFixture",
    headerWidths: mapFixtureHeaderWidths,
    create: () => ({
        values: new Map(),
        byStatus: new Map(),
        nested: new Map(),
        objects: new Map(),
        binaries: new Map(),
        operators: new Map(),
    }) as any as MapFixture,
    fields: [

        rm.mapField<MapFixture, string, number>("values", "Values", (value) => { const buf = new rt.Buffer(); const err = (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })(); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setU32(buf, value as any)); return [buf.writeOffset, err] }, (buf, value) => rt.errU(rt.setU32(buf, value as any)), (buf) => (() => { const [state, err] = rt.getU8(buf); return err !== null ? ["", rt.errU(err)] : rt.resultU(...rt.getText(buf, state)) })(), (buf) => rt.resultU(...rt.getU32(buf)), (left, right) => rt.eqU32(left as any, right as any)),
        rm.mapField<MapFixture, SimOperator, string>("byStatus", "ByStatus", (value) => { const buf = new rt.Buffer(); const err = !IsAssignableSimOperator(value as any) ? new Error(`非法枚举值: ${value as any}`) : rt.errU(rt.setU8(buf, NormalizeSimOperator(value as any) as any)); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })(); return [buf.writeOffset, err] }, (buf, value) => (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })(), (buf) => (() => { const [raw, err] = rt.getU8(buf); if (err !== null) return [DefaultSimOperator(), rt.errU(err)]; const value = raw as SimOperator; return IsSimOperator(value) ? [value, undefined] : [DefaultSimOperator(), new Error(`非法枚举值: ${value}`)] })(), (buf) => (() => { const [state, err] = rt.getU8(buf); return err !== null ? ["", rt.errU(err)] : rt.resultU(...rt.getText(buf, state)) })(), (left, right) => rt.eqText(left as any, right as any)),
        rm.mapField<MapFixture, string, Map<number, string>[]>("nested", "Nested", (value) => { const buf = new rt.Buffer(); const err = (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })(); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = (() => { const [state, err] = rt.listCountState(value.length); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); if (err0 !== null || state === rt.StateZero) return rt.errU(err0); const err1 = rt.setU8(buf, value.length); if (err1 !== null) return rt.errU(err1); for (let i = 0; i < value.length; i++) { const itemErr = (() => { const [state, err] = rt.listCountState(value[i].size); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); if (err0 !== null || state === rt.StateZero) return rt.errU(err0); return rt.setMapBody(buf, value[i], (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setU8(buf, value as any)); return [buf.bytes, err] }, (buf, value) => (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })()) })(); if (itemErr !== undefined) return new Error(`[${i}]: ${itemErr.message}`); } return undefined })(); return [buf.writeOffset, err] }, (buf, value) => (() => { const [state, err] = rt.listCountState(value.length); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); if (err0 !== null || state === rt.StateZero) return rt.errU(err0); const err1 = rt.setU8(buf, value.length); if (err1 !== null) return rt.errU(err1); for (let i = 0; i < value.length; i++) { const itemErr = (() => { const [state, err] = rt.listCountState(value[i].size); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); if (err0 !== null || state === rt.StateZero) return rt.errU(err0); return rt.setMapBody(buf, value[i], (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setU8(buf, value as any)); return [buf.bytes, err] }, (buf, value) => (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })()) })(); if (itemErr !== undefined) return new Error(`[${i}]: ${itemErr.message}`); } return undefined })(), (buf) => (() => { const [state, err] = rt.getU8(buf); return err !== null ? ["", rt.errU(err)] : rt.resultU(...rt.getText(buf, state)) })(), (buf) => (() => { const [state, stateErr] = rt.getU8(buf); if (stateErr !== null) return [[], rt.errU(stateErr)]; const [count, err] = rt.getListCount(buf, state); if (err !== null) return [[], rt.errU(err)]; const values: any[] = new Array(count); for (let i = 0; i < count; i++) { const [item, itemErr] = (() => { const [state, err] = rt.getU8(buf); if (err !== null) return [new Map(), rt.errU(err)]; const [count, countErr] = rt.getMapCount(buf, state); if (countErr !== undefined) return [new Map(), countErr]; return count === 0 ? [new Map(), undefined] : rt.getMapBody(buf, count, (buf) => rt.resultU(...rt.getU8(buf)), (buf) => (() => { const [state, err] = rt.getU8(buf); return err !== null ? ["", rt.errU(err)] : rt.resultU(...rt.getText(buf, state)) })()) })(); if (itemErr !== undefined) return [[], new Error(`[${i}]: ${itemErr.message}`)]; values[i] = item; } return [values, undefined] })(), (left, right) => rt.isArrayValue(left) && rt.isArrayValue(right) && rt.eqList(left as any[], right as any[], (leftItem, rightItem) => leftItem instanceof Map && rightItem instanceof Map && leftItem.size === rightItem.size && Array.from(leftItem).every(([key, value]) => rightItem.has(key) && (rt.eqText(value as any, rightItem.get(key)! as any))))),
        rm.mapField<MapFixture, string, SimInfo>("objects", "Objects", (value) => { const buf = new rt.Buffer(); const err = (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })(); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = setSimInfo(buf, value ?? newSimInfo()); return [buf.writeOffset, err] }, (buf, value) => setSimInfo(buf, value ?? newSimInfo()), (buf) => (() => { const [state, err] = rt.getU8(buf); return err !== null ? ["", rt.errU(err)] : rt.resultU(...rt.getText(buf, state)) })(), (buf) => readSimInfo(buf), (left, right) => eqSimInfo(left as any, right as any)),
        rm.mapField<MapFixture, string, Uint8Array>("binaries", "Binaries", (value) => { const buf = new rt.Buffer(); const err = (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })(); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = (() => { if (!(value instanceof Uint8Array)) return new Error("value is not Uint8Array"); const [state, err] = rt.binState(value.byteLength); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setBin(buf, state, value)) : rt.errU(err0) })(); return [buf.writeOffset, err] }, (buf, value) => (() => { if (!(value instanceof Uint8Array)) return new Error("value is not Uint8Array"); const [state, err] = rt.binState(value.byteLength); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setBin(buf, state, value)) : rt.errU(err0) })(), (buf) => (() => { const [state, err] = rt.getU8(buf); return err !== null ? ["", rt.errU(err)] : rt.resultU(...rt.getText(buf, state)) })(), (buf) => (() => { const [state, err] = rt.getU8(buf); return err !== null ? [new Uint8Array(0), rt.errU(err)] : rt.resultU(...rt.getBin(buf, state)) })(), (left, right) => rt.eqBin(left as any, right as any)),
        rm.mapField<MapFixture, string, SimOperator>("operators", "Operators", (value) => { const buf = new rt.Buffer(); const err = (() => { const [state, err] = rt.textState(value); if (err !== null) return rt.errU(err); const err0 = rt.setU8(buf, state); return err0 === null ? rt.errU(rt.setText(buf, state, value)) : rt.errU(err0) })(); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = !IsAssignableSimOperator(value as any) ? new Error(`非法枚举值: ${value as any}`) : rt.errU(rt.setU8(buf, NormalizeSimOperator(value as any) as any)); return [buf.writeOffset, err] }, (buf, value) => !IsAssignableSimOperator(value as any) ? new Error(`非法枚举值: ${value as any}`) : rt.errU(rt.setU8(buf, NormalizeSimOperator(value as any) as any)), (buf) => (() => { const [state, err] = rt.getU8(buf); return err !== null ? ["", rt.errU(err)] : rt.resultU(...rt.getText(buf, state)) })(), (buf) => (() => { const [raw, err] = rt.getU8(buf); if (err !== null) return [DefaultSimOperator(), rt.errU(err)]; const value = raw as SimOperator; return IsSimOperator(value) ? [value, undefined] : [DefaultSimOperator(), new Error(`非法枚举值: ${value}`)] })(), (left, right) => eqSimOperatorValue(left as any, right as any)),
    ],
});

export const newMapFixture = (): MapFixture => rm.newStruct(mapFixtureMeta, getMapFixture, setMapFixture);
export const isZeroMapFixture = (s: MapFixture | null | undefined): boolean => rm.isZeroStruct(mapFixtureMeta, s);
export const validateMapFixture = (s: MapFixture | null | undefined): rt.Err => rm.validateStruct(mapFixtureMeta, s);
export const getMapFixture = (buf: rt.Buffer): [MapFixture, rt.Err] => rm.getStruct(mapFixtureMeta, buf);
export const setMapFixture = (buf: rt.Buffer, s: MapFixture): rt.Err => rm.setStruct(mapFixtureMeta, buf, s);
export const readMapFixture = (buf: rt.Buffer): [MapFixture, rt.Err] => getMapFixture(buf);
export const eqMapFixture = (a: MapFixture | null | undefined, b: MapFixture | null | undefined): boolean => rm.eqStruct(mapFixtureMeta, a, b);

export const getMapFixtureListBody = (buf: rt.Buffer, state: number): [MapFixture[], rt.Err] => {
    const [list, err] = rt.getDefaultList<MapFixture>(
        buf,
        state,
        () => newMapFixture(),
        (buf) => readMapFixture(buf),
    );
    return [list, err];
};

export const setMapFixtureListBody = (buf: rt.Buffer, state: number, v: MapFixture[]): rt.Err => {
    return rt.setDefaultList<MapFixture>(
        buf,
        state,
        v,
        (item) => isZeroMapFixture(item),
        (buf, item) => setMapFixture(buf, item),
    );
}
