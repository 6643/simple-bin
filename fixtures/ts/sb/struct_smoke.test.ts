import { describe, test } from "node:test";
import assert from "node:assert/strict";

import { Buffer } from "./type.ts";
import { eqSimInfo, getSimInfo, newSimInfo, setSimInfo, validateSimInfo } from "./struct_sim_info.ts";

describe("struct smoke", () => {
    test("SimInfo public api remains usable", () => {
        const value = newSimInfo();
        value.id = 7;
        value.title = "starter";
        value.content = "runtime";
        value.a = true;
        value.c = true;
        value.zip = new Uint8Array([0x01, 0x02, 0x03]);

        assert.equal(validateSimInfo(value), undefined);

        const buf = new Buffer();
        assert.equal(setSimInfo(buf, value), undefined);

        const [decoded, err] = getSimInfo(new Buffer(buf.bytes));
        assert.equal(err, undefined);
        assert.equal(eqSimInfo(value, decoded), true);
    });
});
