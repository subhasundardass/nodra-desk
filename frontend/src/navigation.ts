import type { NavigationDefinition } from "./core/navigation/types";
import { systemNavigation } from "./system/navigation";
import { registeredModules } from "./modules/registry";

export type { AppRoute, NavigationDefinition } from "./core/navigation/types";

/**
 * The application shell consumes one navigation tree assembled from the
 * system-owned screens and independently registered business modules.
 * Keep module navigation out of the system navigation definition.
 */
export const navigationDefinition: NavigationDefinition[] = [
  ...systemNavigation,
  ...registeredModules.flatMap((module) => module.navigation ?? []),
];

export function findActiveNavigation(
  pathname: string,
): NavigationDefinition | undefined {
  function find(
    items: NavigationDefinition[],
  ): NavigationDefinition | undefined {
    for (const item of items) {
      if (
        item.to &&
        (pathname === item.to ||
          (item.to !== "/" && pathname.startsWith(`${item.to}/`)))
      ) {
        return item;
      }
      const child = item.children ? find(item.children) : undefined;
      if (child) return child;
    }
    return undefined;
  }

  return find(navigationDefinition);
}
