import { describe, test } from "node:test";
import assert from "node:assert/strict";

import * as _ from "./_.ts";
import { RpcClient, RpcErrCode } from "./rpc.ts";

const baseUrl = process.env.SB_BASE_URL || "http://127.0.0.1:18080";

describe("rpc smoke", () => {
    test("client construction", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.notEqual(client, undefined);
        assert.equal(typeof RpcErrCode.Ok, "number");
        assert.equal(typeof _, "object");
    });
    test("method userGetAbc exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).userGetAbc, "function");
    });
    test("method userGetAbcd exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).userGetAbcd, "function");
    });
    test("method userSetSimInfo exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).userSetSimInfo, "function");
    });
    test("method mapEcho exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).mapEcho, "function");
    });
    test("method mapGetNested exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).mapGetNested, "function");
    });
    test("method nullableEcho exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).nullableEcho, "function");
    });
    test("method nullableEchoEmpty exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).nullableEchoEmpty, "function");
    });
    test("method getCount exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).getCount, "function");
    });
    test("method getBin exists", () => {
        const client = new RpcClient({ host: baseUrl });
        assert.equal(typeof (client as any).getBin, "function");
    });
});
