import * as rt from "./runtime_core.ts"
import * as rm from "./runtime_meta.ts"
import { DefaultSimOperator, IsAssignableSimOperator, IsDefaultSimOperator, IsSimOperator, NormalizeSimOperator, SimOperator, eqSimOperatorValue, getSimOperatorListBody, setSimOperatorListBody } from "./enum.ts"
import type { SimInfo } from "./struct_sim_info.ts"
import { eqSimInfo, getSimInfoListBody, isZeroSimInfo, newSimInfo, readSimInfo, setSimInfo, setSimInfoListBody, validateSimInfo } from "./struct_sim_info.ts"

export interface NullableFixture extends rt.Serializable, rt.Deserializable {
    scalar: number | null;
    status: SimOperator | null;
    info: SimInfo | null;
    items: (number | null)[];
    values: Map<string, number | null>;
    titles: Map<string, string | null>;
    optionalMap: Map<string, number> | null;
}

const nullableFixtureHeaderWidths = [1, 1, 1, 2, 2, 2, 2] as const;

const nullableFixtureMeta = rm.defineStruct<NullableFixture>({
    name: "NullableFixture",
    headerWidths: nullableFixtureHeaderWidths,
    create: () => ({
        scalar: null,
        status: null,
        info: null,
        items: [],
        values: new Map(),
        titles: new Map(),
        optionalMap: null,
    }) as any as NullableFixture,
    fields: [

        rm.nullableField(rm.scalarField<NullableFixture, number>("scalar", "Scalar", 0, rt.getU32, rt.setU32, rt.eqU32)),
        rm.nullableField(rm.enumField<NullableFixture, SimOperator>("status", "Status", DefaultSimOperator, IsSimOperator, IsAssignableSimOperator, NormalizeSimOperator)),
        rm.nullableField(rm.structField<NullableFixture, SimInfo>("info", "Info", newSimInfo, isZeroSimInfo, readSimInfo, setSimInfo, validateSimInfo, eqSimInfo)),
        rm.defaultListField<NullableFixture, number | null>("items", "Items", () => null, (buf, state) => rt.getNullableList<number>(buf, state, (buf) => rt.resultU(...rt.getU32(buf))), (buf, state, value) => rt.setNullableList<number>(buf, state, value, (buf, item) => rt.errU(rt.setU32(buf, item as any))), (item) => item === null ? undefined : undefined, (item) => item === null, (left, right) => left === null ? right === null : right !== null && (rt.eqU32(left as any, right as any))),
        rm.mapField<NullableFixture, string, number | null>("values", "Values", (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setText(buf, value)); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setU32(buf, value as any)); return [buf.writeOffset, err === null ? undefined : err] }, (buf, value) => { const err = rt.errU(rt.setU32(buf, value as any)); return err === null ? undefined : err }, (buf) => { const [value, err] = rt.resultU(...rt.getText(buf)); return [value, err === null ? undefined : err] }, (buf) => { const [value, err] = rt.resultU(...rt.getU32(buf)); return [value, err === null ? undefined : err] }, (left, right) => left === right, (left, right) => rt.eqU32(left as any, right as any), true),
        rm.mapField<NullableFixture, string, string | null>("titles", "Titles", (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setText(buf, value)); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setText(buf, (value ?? ""))); return [buf.writeOffset, err === null ? undefined : err] }, (buf, value) => { const err = rt.errU(rt.setText(buf, (value ?? ""))); return err === null ? undefined : err }, (buf) => { const [value, err] = rt.resultU(...rt.getText(buf)); return [value, err === null ? undefined : err] }, (buf) => { const [value, err] = rt.resultU(...rt.getText(buf)); return [value, err === null ? undefined : err] }, (left, right) => left === right, (left, right) => rt.eqText((left ?? "") as any, (right ?? "") as any), false),
        rm.nullableEmptyField(rm.mapField<NullableFixture, string, number>("optionalMap", "OptionalMap", (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setText(buf, value)); return [buf.bytes, err] }, (value) => { const buf = new rt.Buffer(); const err = rt.errU(rt.setU32(buf, value as any)); return [buf.writeOffset, err === null ? undefined : err] }, (buf, value) => { const err = rt.errU(rt.setU32(buf, value as any)); return err === null ? undefined : err }, (buf) => { const [value, err] = rt.resultU(...rt.getText(buf)); return [value, err === null ? undefined : err] }, (buf) => { const [value, err] = rt.resultU(...rt.getU32(buf)); return [value, err === null ? undefined : err] }, (left, right) => left === right, (left, right) => rt.eqU32(left as any, right as any), false), new Map()),
    ],
});

export const newNullableFixture = (): NullableFixture => rm.newStruct(nullableFixtureMeta, getNullableFixture, setNullableFixture);
export const isZeroNullableFixture = (s: NullableFixture | null | undefined): boolean => rm.isZeroStruct(nullableFixtureMeta, s);
export const validateNullableFixture = (s: NullableFixture | null | undefined): rt.Err => rm.validateStruct(nullableFixtureMeta, s);
export const getNullableFixture = (buf: rt.Buffer): [NullableFixture, rt.Err] => rm.getStruct(nullableFixtureMeta, buf);
export const setNullableFixture = (buf: rt.Buffer, s: NullableFixture): rt.Err => rm.setStruct(nullableFixtureMeta, buf, s);
export const readNullableFixture = (buf: rt.Buffer): [NullableFixture, rt.Err] => getNullableFixture(buf);
export const eqNullableFixture = (a: NullableFixture | null | undefined, b: NullableFixture | null | undefined): boolean => rm.eqStruct(nullableFixtureMeta, a, b);

export const getNullableFixtureListBody = (buf: rt.Buffer, state: number): [NullableFixture[], rt.Err] => {
    const [list, err] = rt.getDefaultList<NullableFixture>(
        buf,
        state,
        () => newNullableFixture(),
        (buf) => readNullableFixture(buf),
    );
    return [list, err];
};

export const setNullableFixtureListBody = (buf: rt.Buffer, state: number, v: NullableFixture[]): rt.Err => {
    return rt.setDefaultList<NullableFixture>(
        buf,
        state,
        v,
        (item) => isZeroNullableFixture(item),
        (buf, item) => setNullableFixture(buf, item),
    );
}
