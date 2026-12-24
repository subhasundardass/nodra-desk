import { useMemo, useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, ChevronDown, ChevronRight, KeyRound, LoaderCircle, Plus, RefreshCw, Save, Search, ShieldCheck, Trash2, X } from "lucide-react";

import { createAdminRole, deleteAdminRole, listAdminRoles, updateAdminRole, type AdminRole } from "../api/auth";
import { listDocTypes } from "../api/metadata";
import { getApiErrorMessage } from "../api/client";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { InlineFormField } from "../components/ui/inline-form-field";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/admin/roles")({ component: AdminRolesPage });

const actions = [
  { key: "read", label: "Read" },
  { key: "create", label: "Create" },
  { key: "update", label: "Update" },
  { key: "delete", label: "Delete" },
  { key: "submit", label: "Submit" },
  { key: "cancel", label: "Cancel" },
] as const;

type DocTypeItem = { name: string; module: string; is_child?: boolean };

function AdminRolesPage() {
  const queryClient = useQueryClient();
  const [selectedRole, setSelectedRole] = useState<string | null>(null);
  const [roleName, setRoleName] = useState("");
  const [permissions, setPermissions] = useState<string[]>([]);
  const [savedPermissions, setSavedPermissions] = useState<string[]>([]);
  const [search, setSearch] = useState("");
  const [expandedModules, setExpandedModules] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const rolesQuery = useQuery({ queryKey: ["admin", "roles"], queryFn: listAdminRoles });
  const docTypesQuery = useQuery({ queryKey: ["metadata", "published-doctypes"], queryFn: listDocTypes, staleTime: 60_000 });

  const allDocTypes = useMemo(() => (docTypesQuery.data ?? [])
    .map((item) => item.definition)
    .filter((item): item is typeof item & { name: string; module: string } => Boolean(item?.name))
    .sort((a, b) => a.name.localeCompare(b.name)), [docTypesQuery.data]);

  const filteredDocTypes = useMemo(() => {
    const term = search.trim().toLowerCase();
    return term ? allDocTypes.filter((item) => item.name.toLowerCase().includes(term) || item.module.toLowerCase().includes(term)) : allDocTypes;
  }, [allDocTypes, search]);

  const moduleGroups = useMemo(() => {
    const groups = new Map<string, typeof filteredDocTypes>();
    for (const item of filteredDocTypes) {
      const module = item.module || "Other";
      groups.set(module, [...(groups.get(module) ?? []), item]);
    }
    return [...groups.entries()].sort(([a], [b]) => a.localeCompare(b));
  }, [filteredDocTypes]);

  const isDirty = permissions.length !== savedPermissions.length || permissions.some((grant) => !savedPermissions.includes(grant));

  const saveRole = useMutation({
    mutationFn: () => selectedRole ? updateAdminRole(selectedRole, permissions) : createAdminRole(roleName, permissions),
    onSuccess: async (role) => {
      await queryClient.invalidateQueries({ queryKey: ["admin", "roles"] });
      setSelectedRole(role.name);
      setRoleName(role.name);
      setPermissions([...(role.permissions ?? [])]);
      setSavedPermissions([...(role.permissions ?? [])]);
      setError("");
      setSuccess(`Saved role "${role.name}".`);
    },
    onError: (cause) => { setError(getApiErrorMessage(cause, "Could not save the role.")); setSuccess(""); },
  });

  const removeRole = useMutation({
    mutationFn: deleteAdminRole,
    onSuccess: async () => { await queryClient.invalidateQueries({ queryKey: ["admin", "roles"] }); resetForm(); setSuccess("Role deleted."); },
    onError: (cause) => { setError(getApiErrorMessage(cause, "Could not delete the role.")); setSuccess(""); },
  });

  function resetForm() {
    setSelectedRole(null); setRoleName(""); setPermissions([]); setSavedPermissions([]); setSearch(""); setError(""); setSuccess("");
  }
  function editRole(role: AdminRole) {
    setSelectedRole(role.name); setRoleName(role.name);
    setPermissions([...(role.permissions ?? [])]); setSavedPermissions([...(role.permissions ?? [])]);
    setError(""); setSuccess("");
  }
  function setGrants(grants: string[], enabled: boolean) {
    setPermissions((current) => enabled
      ? [...new Set([...current, ...grants])]
      : current.filter((grant) => !grants.includes(grant)));
    setError(""); setSuccess("");
  }
  function toggleGrant(doctype: string, action: string, checked: boolean) {
    setGrants([`${doctype}:${action}`], checked);
  }
  function toggleModule(module: string) {
    setExpandedModules((current) => current.includes(module) ? current.filter((item) => item !== module) : [...current, module]);
  }

  const knownDocTypes = new Set(allDocTypes.map((item) => item.name));
  const otherGrants = permissions.filter((grant) => {
    const separator = grant.lastIndexOf(":");
    return separator > 0 && !knownDocTypes.has(grant.slice(0, separator));
  });
  const visibleGrants = filteredDocTypes.flatMap((doctype) => actions.map((action) => `${doctype.name}:${action.key}`));
  const selectedCount = permissions.length;

  return (
    <div className="workspace-page">
      <WorkspaceHeader eyebrow="ADMINISTRATION / ROLES" title="Roles & permissions"
        description="Manage role access to DocTypes and their available actions."
        actions={<Button type="button" variant="secondary" disabled={rolesQuery.isFetching || docTypesQuery.isFetching} onClick={() => { void rolesQuery.refetch(); void docTypesQuery.refetch(); }}><RefreshCw size={13} /> Refresh</Button>}
      />

      <div className="grid min-w-0 grid-cols-1 items-start gap-3 xl:grid-cols-[260px_minmax(0,1fr)]">
        <WorkspaceSection className="workspace-form-panel min-w-0">
          <div className="workspace-panel-heading">
            <div><h2><KeyRound size={15} /> Roles</h2><p>{rolesQuery.data?.length ?? 0} configured</p></div>
            <Button type="button" size="sm" variant="secondary" onClick={resetForm}><Plus size={12} /> New</Button>
          </div>
          {rolesQuery.isLoading ? <p className="metadata-form-state"><LoaderCircle size={14} className="animate-spin" /> Loading roles…</p>
            : rolesQuery.isError ? <p className="metadata-form-error" role="alert">{getApiErrorMessage(rolesQuery.error, "Could not load roles.")}</p>
            : <div className="flex flex-col gap-1">
              {(rolesQuery.data ?? []).map((role) => (
                <button key={role.name} type="button" onClick={() => editRole(role)}
                  className={`flex w-full items-center justify-between gap-2 rounded border px-3 py-2 text-left transition-colors ${selectedRole === role.name ? "border-primary/50 bg-primary/5" : "border-transparent hover:border-border hover:bg-muted/40"}`}>
                  <span className="min-w-0"><span className="block truncate text-sm font-medium">{role.name}</span><span className="text-xs text-muted-foreground">{role.user_count} users · {role.permissions.length} grants</span></span>
                  {selectedRole === role.name && <CheckCircle2 size={15} className="shrink-0 text-primary" />}
                </button>
              ))}
              {!rolesQuery.data?.length && <p className="py-4 text-center text-xs text-muted-foreground">No roles found.</p>}
            </div>}
        </WorkspaceSection>

        <WorkspaceSection className="workspace-form-panel min-w-0">
          <div className="workspace-panel-heading">
            <div><h2><ShieldCheck size={15} /> {selectedRole ? selectedRole : "New role"} {isDirty && <span className="ml-2 text-xs font-normal text-amber-600">Unsaved changes</span>}</h2><p>Assign permissions by module and DocType.</p></div>
            {selectedRole && <Button type="button" variant="ghost" size="sm" onClick={resetForm}>New role</Button>}
          </div>

          <div className="inline-document-grid admin-roles-form">
            <InlineFormField label="Role name" htmlFor="admin-role-name" required>
              <Input id="admin-role-name" required maxLength={64} disabled={selectedRole !== null} value={roleName} onChange={(event) => setRoleName(event.target.value)} placeholder="e.g. Sales Manager" />
            </InlineFormField>

            <div className="inline-document-wide min-w-0">
              <div className="mb-3 flex flex-wrap items-end justify-between gap-3">
                <div><p className="erp-form-field-label">DocType access</p><p className="text-xs text-muted-foreground">Tick the actions this role can perform. Changes are saved when you select Save role.</p></div>
                <div className="flex items-center gap-2 text-xs text-muted-foreground"><span className="font-semibold tabular-nums text-foreground">{selectedCount}</span> permissions selected</div>
              </div>

              <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
                <div className="relative min-w-[220px] max-w-sm flex-1">
                  <Search size={14} className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-muted-foreground" />
                  <Input aria-label="Search DocTypes" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Find a DocType or module…" className="pl-8 pr-8" />
                  {search && <button type="button" aria-label="Clear search" onClick={() => setSearch("")} className="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"><X size={13} /></button>}
                </div>
                <div className="flex items-center gap-1">
                  <Button type="button" size="sm" variant="secondary" disabled={!visibleGrants.length} onClick={() => setGrants(visibleGrants, true)}>Select visible</Button>
                  <Button type="button" size="sm" variant="ghost" disabled={!visibleGrants.some((grant) => permissions.includes(grant))} onClick={() => setGrants(visibleGrants, false)}>Clear visible</Button>
                </div>
              </div>

              {docTypesQuery.isLoading ? <p className="metadata-form-state"><LoaderCircle size={14} className="animate-spin" /> Loading published DocTypes…</p>
                : docTypesQuery.isError ? <p className="metadata-form-error" role="alert">{getApiErrorMessage(docTypesQuery.error, "Could not load published DocTypes.")}</p>
                : <div className="flex flex-col gap-2">
                  {moduleGroups.map(([module, items]) => {
                    const expanded = search.trim().length > 0 || expandedModules.includes(module);
                    const moduleGrants = items.flatMap((doctype) => actions.map((action) => `${doctype.name}:${action.key}`));
                    const moduleSelected = moduleGrants.filter((grant) => permissions.includes(grant)).length;
                    return <section key={module} className="overflow-hidden rounded border border-border">
                      <div className="flex flex-wrap items-center justify-between gap-2 bg-muted/30 px-3 py-2">
                        <button type="button" className="flex min-w-0 items-center gap-2 text-left" onClick={() => toggleModule(module)}>
                          {expanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                          <span className="text-sm font-semibold">{module}</span>
                          <span className="text-xs text-muted-foreground">{items.length} DocTypes · {moduleSelected}/{moduleGrants.length} grants</span>
                        </button>
                        <Button type="button" size="sm" variant="ghost" onClick={() => setGrants(moduleGrants, moduleSelected !== moduleGrants.length)}>
                          {moduleSelected === moduleGrants.length ? "Clear module" : "Select module"}
                        </Button>
                      </div>
                      {expanded && <div className="overflow-x-auto">
                        <table className="erp-data-table min-w-[680px]">
                          <thead><tr><th>DocType</th>{actions.map((action) => <th key={action.key} className="text-center">{action.label}</th>)}<th className="text-right">All</th></tr></thead>
                          <tbody>{items.map((doctype) => {
                            const rowGrants = actions.map((action) => `${doctype.name}:${action.key}`);
                            const rowSelected = rowGrants.filter((grant) => permissions.includes(grant)).length;
                            return <tr className="erp-data-table-row" key={doctype.name}>
                              <td className="erp-data-table-cell"><span className="font-medium">{doctype.name}</span>{doctype.is_child && <span className="ml-2 text-[10px] text-muted-foreground">Child</span>}</td>
                              {actions.map((action) => <td className="erp-data-table-cell text-center" key={action.key}><input className="accent-primary" type="checkbox" aria-label={`${doctype.name} ${action.label}`} checked={permissions.includes(`${doctype.name}:${action.key}`)} onChange={(event) => toggleGrant(doctype.name, action.key, event.target.checked)} /></td>)}
                              <td className="erp-data-table-cell text-right"><Button type="button" size="xs" variant="ghost" onClick={() => setGrants(rowGrants, rowSelected !== rowGrants.length)}>{rowSelected === rowGrants.length ? "Clear" : "All"}</Button></td>
                            </tr>;
                          })}</tbody>
                        </table>
                      </div>}
                    </section>;
                  })}
                  {!moduleGroups.length && <p className="rounded border border-dashed border-border px-3 py-8 text-center text-sm text-muted-foreground">No published DocTypes match your search.</p>}
                </div>}
            </div>

            {otherGrants.length > 0 && <div className="inline-document-wide">
              <p className="erp-form-field-label mb-2">Other existing grants</p>
              <div className="flex flex-wrap gap-2 rounded border border-border p-2">{otherGrants.map((grant) => <span key={grant} className="erp-badge erp-badge--outline">{grant}</span>)}</div>
              <p className="mt-1 text-xs text-muted-foreground">These grants are preserved because their resources are not in the published DocType list.</p>
            </div>}

            {error && <p className="auth-error inline-document-wide" role="alert">{error}</p>}
            {success && <p className="account-profile-success inline-document-wide" role="status"><CheckCircle2 size={14} /> {success}</p>}
            <div className="inline-document-wide flex flex-wrap items-center justify-between gap-2 border-t border-border pt-3">
              <div className="flex items-center gap-2">
                <Button type="button" onClick={() => saveRole.mutate()} disabled={saveRole.isPending || !roleName.trim() || docTypesQuery.isError || (selectedRole !== null && !isDirty)}>
                  {saveRole.isPending ? <LoaderCircle size={14} className="animate-spin" /> : selectedRole ? <Save size={14} /> : <Plus size={14} />}
                  {saveRole.isPending ? "Saving…" : selectedRole ? "Save changes" : "Create role"}
                </Button>
                {selectedRole && isDirty && <Button type="button" size="sm" variant="ghost" onClick={() => { setPermissions([...savedPermissions]); setError(""); setSuccess(""); }}>Discard changes</Button>}
              </div>
              {selectedRole && selectedRole !== "Administrator" && <Button type="button" variant="destructive" disabled={removeRole.isPending || (rolesQuery.data?.find((role) => role.name === selectedRole)?.user_count ?? 0) > 0} onClick={() => removeRole.mutate(selectedRole)}>
                {removeRole.isPending ? <LoaderCircle size={13} className="animate-spin" /> : <Trash2 size={13} />} Delete role
              </Button>}
            </div>
            {selectedRole && selectedRole !== "Administrator" && (rolesQuery.data?.find((role) => role.name === selectedRole)?.user_count ?? 0) > 0 && <p className="inline-document-wide text-xs text-muted-foreground">This role is assigned to users and cannot be deleted.</p>}
          </div>
        </WorkspaceSection>
      </div>
    </div>
  );
}
