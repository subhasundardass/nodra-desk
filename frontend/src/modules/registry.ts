import type { NavigationDefinition } from "../core/navigation/types";

/**
 * A business module owns its pages, data access, components and navigation.
 * Register a module here only when its implementation and route adapters exist.
 */
export interface ApplicationModule {
  id: string;
  label: string;
  navigation?: NavigationDefinition[];
}

/**
 * Empty by default: System navigation must not contain business-module links.
 * Accounting, Inventory, CRM and other modules can be registered independently.
 */
export const registeredModules: ApplicationModule[] = [];
