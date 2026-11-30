/**
 * @jest-environment jsdom
 */
import type { ReactNode } from "react";
import { render, screen, waitFor } from "@testing-library/react";
import "@testing-library/jest-dom";
import { MemoryRouter, Route, Routes } from "react-router-dom";

let mockProductionMode: boolean | undefined;

jest.mock("../../src/appConfig.ts", () => ({
  getConfig: () => ({ productionMode: mockProductionMode }),
}));

jest.mock("../../src/pages/PageWithSidebar", () => ({
  __esModule: true,
  default: ({ children }: { children: ReactNode }) => <>{children}</>,
}));

jest.mock("../../src/components/dev_tools/DevToolsSidebar", () => ({
  DevToolsSidebar: () => null,
}));

import DevTools from "../../src/pages/DevTools";

function renderDevTools(productionMode?: boolean) {
  mockProductionMode = productionMode;

  return render(
    <MemoryRouter initialEntries={["/devtools/maas/kafka"]}>
      <Routes>
        <Route path="/devtools" element={<DevTools />}>
          <Route path="maas/kafka" element={<p>Kafka Dev Tools page</p>} />
        </Route>
        <Route path="/not-found" element={<p>Not found</p>} />
      </Routes>
    </MemoryRouter>,
  );
}

describe("DevTools route", () => {
  it("should redirect direct visits to not found in production mode", async () => {
    renderDevTools(true);

    await waitFor(() =>
      expect(screen.getByText("Not found")).toBeInTheDocument(),
    );
    expect(screen.queryByText("Kafka Dev Tools page")).not.toBeInTheDocument();
  });

  it("should keep the direct route available when production mode is false", () => {
    renderDevTools(false);

    expect(screen.getByText("Kafka Dev Tools page")).toBeInTheDocument();
  });

  it("should keep the direct route available when production mode is unspecified", () => {
    renderDevTools();

    expect(screen.getByText("Kafka Dev Tools page")).toBeInTheDocument();
  });
});
