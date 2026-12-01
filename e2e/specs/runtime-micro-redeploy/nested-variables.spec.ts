import { test, expect } from "../../support/fixtures.js";
import { release, type Built } from "../../support/cleanup.js";
import { DEPLOY_TIMEOUT, MICRO_READY_TIMEOUT, SEED_LOGGING, waitForRoutes } from "../../support/corpus.js";
import {
  createScriptChain,
  deleteDomain,
  deployToDomain,
  dispatchToDomain,
  tokenedDomain,
  type TokenedDomain,
} from "../../support/deployable.js";
import { deploymentRows } from "../../support/spec-owned.js";
import { tokenized } from "../../support/run.js";
import { callChain } from "../../support/sessions.js";

const SETUP_TIMEOUT = MICRO_READY_TIMEOUT + 60_000;
const CASE_TIMEOUT = DEPLOY_TIMEOUT + MICRO_READY_TIMEOUT + 60_000;

const built: Built = { chains: [], services: [] };
let domain: TokenedDomain | undefined;
let directChain: Awaited<ReturnType<typeof createScriptChain>>;

test.describe("nested variable values on the micro engine", { tag: ["@catalog", "@engine", "@slow"] }, () => {
  test.beforeAll(async ({ catalog, folder, run, microDomainState }) => {
    test.setTimeout(SETUP_TIMEOUT);
    const leaf = tokenized(run, "nested-leaf");
    const composed = tokenized(run, "nested-value");
    await catalog.addCommonVariables({ [leaf]: "value", [composed]: `some-#{${leaf}}` });
    built.services.push({
      name: `the common variables ${leaf} and ${composed}`,
      remove: () => catalog.deleteCommonVariables([leaf, composed]),
    });

    directChain = await createScriptChain(
      catalog,
      run,
      {
        what: "nested-variable-direct",
        parentId: folder.id,
        script: `exchange.getMessage().setBody("#{${leaf}}")`,
        scriptName: "Read Variable",
        logging: SEED_LOGGING,
      },
      built.chains,
    );
    domain = tokenedDomain(run, "nested-variables", microDomainState);
    await deployToDomain(catalog, domain, [directChain]);
  });

  test.afterAll(async ({ catalog }) => {
    if (domain) await deleteDomain(catalog, domain);
    await release(catalog, built, false);
  });

  // Shown failing: the base micro unit test throws; the hosted case could not reach this assertion because its healthy control failed readiness.
  test("keeps references inside variable values literal", async ({ request, catalog, folder, run }) => {
    test.setTimeout(CASE_TIMEOUT);
    const target = domain as TokenedDomain;
    const leaf = tokenized(run, "nested-leaf");
    const composed = tokenized(run, "nested-value");

    const directCall = await callChain(request, target.env.chainUrl(directChain.contextPath), { data: {} });
    expect(directCall.response.status()).toBe(200);
    expect(await directCall.response.text()).toBe("value");

    const nestedChain = await createScriptChain(
      catalog,
      run,
      {
        what: "nested-variable-value",
        parentId: folder.id,
        script: `exchange.getMessage().setBody("#{${composed}}")`,
        scriptName: "Read Nested Variable",
        logging: SEED_LOGGING,
      },
      built.chains,
    );
    await dispatchToDomain(catalog, target, [nestedChain]);

    let rows: string[] = [];
    await expect
      .poll(
        async () => {
          rows = await deploymentRows(catalog, nestedChain.id);
          return rows.some((row) => row.startsWith("DEPLOYED") || row.includes("Couldn't resolve variables"));
        },
        { timeout: DEPLOY_TIMEOUT, message: "the micro engine did not report the nested-variable deployment" },
      )
      .toBe(true);
    expect(rows).toEqual(["DEPLOYED: "]);

    await waitForRoutes(target.env, [nestedChain], MICRO_READY_TIMEOUT);
    const { response } = await callChain(request, target.env.chainUrl(nestedChain.contextPath), { data: {} });
    expect(response.status()).toBe(200);
    expect(await response.text()).toBe(`some-#{${leaf}}`);
  });
});
