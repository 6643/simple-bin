import * as rt from "./runtime_core.ts"
import * as rm from "./runtime_meta.ts"
import { DefaultOrderStatus, IsAssignableOrderStatus, IsDefaultOrderStatus, IsOrderStatus, NormalizeOrderStatus, OrderStatus, eqOrderStatusValue, getOrderStatusListBody, setOrderStatusListBody } from "./enum.ts"
import type { SimInfo } from "./struct_sim_info.ts"
import { eqSimInfo, getSimInfoListBody, isZeroSimInfo, newSimInfo, readSimInfo, setSimInfo, setSimInfoListBody, validateSimInfo } from "./struct_sim_info.ts"

export interface RechargeA extends rt.Serializable, rt.Deserializable {
    // abcd
    id: number;
    type: OrderStatus[];
    phone: string[];
    si: SimInfo;
    aid: number;
}

const rechargeAHeaderWidths = [1, 2, 2, 1, 1] as const;

const rechargeAMeta = rm.defineStruct<RechargeA>({
    name: "RechargeA",
    headerWidths: rechargeAHeaderWidths,
    create: () => ({
        id: 0,
        type: [],
        phone: [],
        si: newSimInfo(),
        aid: 0,
    }) as any as RechargeA,
    fields: [

        rm.scalarField<RechargeA, number>("id", "Id", 0, rt.getU32, rt.setU32, rt.eqU32),
        rm.defaultListField<RechargeA, OrderStatus>("type", "Type", DefaultOrderStatus, getOrderStatusListBody, setOrderStatusListBody, (item) => IsAssignableOrderStatus(item as any) ? undefined : new Error(`非法枚举值: ${item as any}`), (item) => IsDefaultOrderStatus(item as any), (left, right) => NormalizeOrderStatus(left as any) === NormalizeOrderStatus(right as any)),
        rm.textListField<RechargeA>("phone", "Phone"),
        rm.structField<RechargeA, SimInfo>("si", "Si", newSimInfo, isZeroSimInfo, readSimInfo, setSimInfo, validateSimInfo, eqSimInfo),
        rm.scalarField<RechargeA, number>("aid", "Aid", 0, rt.getU32, rt.setU32, rt.eqU32),
    ],
});

export const newRechargeA = (): RechargeA => rm.newStruct(rechargeAMeta, getRechargeA, setRechargeA);
export const isZeroRechargeA = (s: RechargeA | null | undefined): boolean => rm.isZeroStruct(rechargeAMeta, s);
export const validateRechargeA = (s: RechargeA | null | undefined): rt.Err => rm.validateStruct(rechargeAMeta, s);
export const getRechargeA = (buf: rt.Buffer): [RechargeA, rt.Err] => rm.getStruct(rechargeAMeta, buf);
export const setRechargeA = (buf: rt.Buffer, s: RechargeA): rt.Err => rm.setStruct(rechargeAMeta, buf, s);
export const readRechargeA = (buf: rt.Buffer): [RechargeA, rt.Err] => getRechargeA(buf);
export const eqRechargeA = (a: RechargeA | null | undefined, b: RechargeA | null | undefined): boolean => rm.eqStruct(rechargeAMeta, a, b);

export const getRechargeAListBody = (buf: rt.Buffer, state: number): [RechargeA[], rt.Err] => {
    const [list, err] = rt.getDefaultList<RechargeA>(
        buf,
        state,
        () => newRechargeA(),
        (buf) => readRechargeA(buf),
    );
    return [list, err];
};

export const setRechargeAListBody = (buf: rt.Buffer, state: number, v: RechargeA[]): rt.Err => {
    return rt.setDefaultList<RechargeA>(
        buf,
        state,
        v,
        (item) => isZeroRechargeA(item),
        (buf, item) => setRechargeA(buf, item),
    );
}
