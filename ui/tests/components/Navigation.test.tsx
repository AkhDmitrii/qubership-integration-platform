/**
 * @jest-environment jsdom
 */
import { render, screen } from "@testing-library/react";
import "@testing-library/jest-dom";
import { MemoryRouter } from "react-router-dom";

let mockProductionMode: boolean | undefined;

jest.mock("../../src/permissions/usePermissions.tsx", () => ({
  usePermissions: () => ({
    chain: ["list"],
    service: ["list"],
    adminTools: ["read"],
    devTools: ["read"],
  }),
}));

jest.mock("../../src/appConfig.ts", () => ({
  getConfig: () => ({ productionMode: mockProductionMode }),
}));

jest.mock("../../src/api/rest/vscodeExtensionApi.ts", () => ({
  isVsCode: false,
}));

jest.mock("../../src/hooks/useDocumentation.ts", () => ({
  useDocumentation: () => ({ openContextDoc: jest.fn() }),
}));

jest.mock("../../src/icons/IconProvider.tsx", () => ({
  OverridableIcon: ({ name }: { name: string }) => <span>{name}</span>,
}));

jest.mock("../../src/components/notifications/NotificationBar.tsx", () => ({
  NotificationBar: () => null,
}));

jest.mock("../../src/components/ai/AiAssistant.tsx", () => ({
  AiAssistant: () => null,
}));

jest.mock("../../src/ai/appConfig", () => ({
  useIsAiServiceAvailable: () => false,
}));

jest.mock("../../src/components/UserMenu.tsx", () => ({
  UserMenu: () => null,
}));

import Navigation from "../../src/components/Navigation.tsx";

function renderNavigation() {
  return render(
    <MemoryRouter>
      <Navigation />
    </MemoryRouter>,
  );
}

describe("Navigation", () => {
  beforeEach(() => {
    mockProductionMode = undefined;
  });

  it("should hide Dev Tools and keep the other main sections in production mode", () => {
    mockProductionMode = true;

    renderNavigation();

    expect(
      screen.queryByRole("link", { name: "Dev Tools" }),
    ).not.toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Chains" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Services" })).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Admin Tools" }),
    ).toBeInTheDocument();
  });

  it("should show Dev Tools when production mode is false", () => {
    mockProductionMode = false;

    renderNavigation();

    expect(screen.getByRole("link", { name: "Dev Tools" })).toBeInTheDocument();
  });

  it("should show Dev Tools when production mode is unspecified", () => {
    renderNavigation();

    expect(screen.getByRole("link", { name: "Dev Tools" })).toBeInTheDocument();
  });
});
