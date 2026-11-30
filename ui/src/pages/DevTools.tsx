import React from "react";
import PageWithSidebar from "./PageWithSidebar";
import { Navigate, Outlet } from "react-router-dom";
import { DevToolsSidebar } from "../components/dev_tools/DevToolsSidebar";
import { getConfig } from "../appConfig.ts";

const DevTools: React.FC = () => {
  if (getConfig().productionMode === true) {
    return <Navigate to="/not-found" replace />;
  }

  return (
    <PageWithSidebar sidebar={<DevToolsSidebar collapsed={false} />}>
      <Outlet />
    </PageWithSidebar>
  );
};

export default DevTools;
