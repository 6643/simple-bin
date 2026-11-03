import { describe, test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const goRunPattern = (name: string): string => `^${name}$`;
const hasGo = spawnSync("go", ["version"], { encoding: "utf8" }).status === 0;
const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../../..");

const runGoCrossTest = (name: string): void => {
    const proc = spawnSync("go", ["test", "./fixtures/go/sb", "-run", goRunPattern(name), "-count=1"], {
        cwd: repoRoot,
        env: { ...process.env, GOCACHE: "/tmp/go-build" },
        encoding: "utf8",
    });
    const output = `${proc.stdout ?? ""}\n${proc.stderr ?? ""}`.trim();
    assert.equal(proc.status, 0, output);
};

describe("cross consistency", () => {
    test("go test pattern is anchored", () => {
        assert.equal(goRunPattern("TestCrossLanguageWireConsistency"), "^TestCrossLanguageWireConsistency$");
    });

    test("go-ts wire consistency passes", { skip: !hasGo, timeout: 60000 }, () => {
        runGoCrossTest("TestCrossLanguageWireConsistency");
    });

    test("go-ts random wire consistency passes", { skip: !hasGo, timeout: 60000 }, () => {
        runGoCrossTest("TestCrossLanguageWireConsistencyRandom");
    });

    test("go-ts malformed wire cases reject", { skip: !hasGo, timeout: 60000 }, () => {
        runGoCrossTest("TestCrossLanguageWireRejectsMalformedInputs");
    });
});
