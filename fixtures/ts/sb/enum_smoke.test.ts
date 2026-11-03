import { describe, test } from "node:test";
import assert from "node:assert/strict";

import * as _ from "./_.ts";

describe("enum smoke", () => {
    test("AccountStatus validator accepts generated values", () => {
        assert.equal(_.IsAccountStatus(_.AccountStatus.Offline), true);
        assert.equal(_.IsAccountStatus(_.AccountStatus.Deleted), true);
        assert.equal(_.IsAccountStatus(3 as any), false);
    });
    test("Type validator accepts generated values", () => {
        assert.equal(_.IsType(_.Type.Sim), true);
        assert.equal(_.IsType(_.Type.Recharge), true);
        assert.equal(_.IsType(2 as any), false);
    });
    test("Status validator accepts generated values", () => {
        assert.equal(_.IsStatus(_.Status.Ok), true);
        assert.equal(_.IsStatus(_.Status.One), true);
        assert.equal(_.IsStatus(8 as any), false);
    });
    test("StatusA validator accepts generated values", () => {
        assert.equal(_.IsStatusA(_.StatusA.Ok), true);
        assert.equal(_.IsStatusA(_.StatusA.Seven), true);
        assert.equal(_.IsStatusA(8 as any), false);
    });
    test("ItemStatus validator accepts generated values", () => {
        assert.equal(_.IsItemStatus(_.ItemStatus.Offline), true);
        assert.equal(_.IsItemStatus(_.ItemStatus.Online), true);
        assert.equal(_.IsItemStatus(2 as any), false);
    });
    test("SimPickPhone validator accepts generated values", () => {
        assert.equal(_.IsSimPickPhone(_.SimPickPhone.No), true);
        assert.equal(_.IsSimPickPhone(_.SimPickPhone.Abcc), true);
        assert.equal(_.IsSimPickPhone(2 as any), false);
    });
    test("SimOperator validator accepts generated values", () => {
        assert.equal(_.IsSimOperator(_.SimOperator.Zz), true);
        assert.equal(_.IsSimOperator(_.SimOperator.B), true);
        assert.equal(_.IsSimOperator(0 as any), false);
    });
    test("OrderStatus validator accepts generated values", () => {
        assert.equal(_.IsOrderStatus(_.OrderStatus.Pending), true);
        assert.equal(_.IsOrderStatus(_.OrderStatus.Settled), true);
        assert.equal(_.IsOrderStatus(7 as any), false);
    });
});
