import type { ApplicationModule } from "../registry";
import { accountingNavigation } from "./navigation";

/**
 * Accounting is a business module. Its pages and navigation remain owned
 * by this module; the application registry only exposes its entry point.
 */
export const accountingModule: ApplicationModule = {
  id: "accounting",
  label: "Accounting",
  navigation: accountingNavigation,
};
