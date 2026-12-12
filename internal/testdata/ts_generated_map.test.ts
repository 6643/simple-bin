import assert from "node:assert/strict";
import { test } from "node:test";

import { Buffer } from "./runtime_base.ts";
import { RpcClient, RpcErrCode } from "./rpc.ts";
import { getInventory, newInventory, setInventory } from "./struct_inventory.ts";

test("generated struct map fields round trip scalar, text, bin, and recursive values", () => {
    const value = newInventory();
    value.counts = new Map([["z", 9], ["a", 1]]);
    value.titles = new Map([["hello", "world"]]);
    value.blobs = new Map([["blob", new Uint8Array([1, 3, 5])]]);
    value.nested = new Map([["numbers", [2, 4, 6]]]);
    value.deep = new Map([["outer", new Map([["inner", 42]])]]);
    value.items = new Map([["zero", null]]);
    value.boolLists = new Map([["flags", [true, false]]]);
    value.textLists = new Map([["words", ["hello", "世界"]]]);
    value.binLists = new Map([["blobs", [new Uint8Array([1, 2]), new Uint8Array([3])]]]);

    const buf = new Buffer();
    assert.equal(setInventory(buf, value), undefined);
    const [decoded, err] = getInventory(new Buffer(buf.bytes));
    assert.equal(err, undefined);
    assert.deepEqual([...decoded.counts], [["a", 1], ["z", 9]]);
    assert.deepEqual([...decoded.titles], [["hello", "world"]]);
    assert.deepEqual([...decoded.blobs.get("blob")!], [1, 3, 5]);
    assert.deepEqual(decoded.nested.get("numbers"), [2, 4, 6]);
    assert.deepEqual([...(decoded.deep.get("outer") as Map<string, number>)], [["inner", 42]]);
    assert.ok(decoded.items.get("zero") !== null);
    assert.deepEqual(decoded.boolLists.get("flags"), [true, false]);
    assert.deepEqual(decoded.textLists.get("words"), ["hello", "世界"]);
    assert.deepEqual(decoded.binLists.get("blobs")?.map((value) => [...value]), [[1, 2], [3]]);
});

test("generated direct RPC map codecs round trip binary and recursive list values", async () => {
    const originalFetch = globalThis.fetch;
    let fetchCalls = 0;
    globalThis.fetch = async (_input, init) => {
        fetchCalls++;
        return new Response(init?.body as BodyInit);
    };
    try {
        const client = new RpcClient({ host: "http://127.0.0.1" });
        const binary = new Map([["blob", new Uint8Array([7, 8, 9])]]);
        const [binaryResult, binaryStatus] = await client.echoBinary(binary);
        assert.equal(binaryStatus, RpcErrCode.Ok);
        assert.deepEqual([...binaryResult.get("blob")!], [7, 8, 9]);

        const nested = new Map([["numbers", [3, 6, 9]]]);
        const [nestedResult, nestedStatus] = await client.echoNested(nested);
        assert.equal(nestedStatus, RpcErrCode.Ok);
        assert.deepEqual(nestedResult.get("numbers"), [3, 6, 9]);

        const textLists = new Map([["words", ["hello", "世界"]]]);
        const [textListResult, textListStatus] = await client.echoTextLists(textLists);
        assert.equal(textListStatus, RpcErrCode.Ok);
        assert.deepEqual(textListResult.get("words"), ["hello", "世界"]);

        const badListValue = newInventory();
        badListValue.nested = new Map([["bad", { length: 0 } as any]]);
        assert.match(setInventory(new Buffer(), badListValue)?.message ?? "", /array/i);

        const badMapValue = newInventory();
        badMapValue.deep = new Map([["bad", { size: 0 } as any]]);
        assert.match(setInventory(new Buffer(), badMapValue)?.message ?? "", /map/i);

        const callsBeforeInvalidMap = fetchCalls;
        const [, invalidMapStatus] = await client.echoNested({ size: 0 } as any);
        assert.equal(invalidMapStatus, RpcErrCode.ReqErr);
        assert.equal(fetchCalls, callsBeforeInvalidMap);

        const [, nullMapStatus] = await client.echoNested(null as any);
        assert.equal(nullMapStatus, RpcErrCode.ReqErr);
        assert.equal(fetchCalls, callsBeforeInvalidMap);
    } finally {
        globalThis.fetch = originalFetch;
    }
});
