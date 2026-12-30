import type { NavigationDefinition } from "../core/navigation/types";
import { accountingModule } from "./accounting";
import { baseModule } from "./base";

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
 * Business modules are registered independently from Nodra Desk system
 * navigation. Each module owns its navigation and page implementations.
 */
export const registeredModules: ApplicationModule[] = [
  baseModule,
  accountingModule,
];
