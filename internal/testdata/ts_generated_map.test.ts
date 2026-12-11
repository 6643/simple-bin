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
});

test("generated direct RPC map codecs round trip binary and recursive list values", async () => {
    const originalFetch = globalThis.fetch;
    globalThis.fetch = async (_input, init) => new Response(init?.body as BodyInit);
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
    } finally {
        globalThis.fetch = originalFetch;
    }
});
