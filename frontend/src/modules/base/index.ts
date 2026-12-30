import type { ApplicationModule } from "../registry";
import { baseNavigation } from "./navigation";

export const baseModule: ApplicationModule = {
  id: "base",
  label: "Base",
  navigation: baseNavigation,
};
