import { useMemo, useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, KeyRound, LoaderCircle, Plus, RefreshCw, Save, ShieldCheck, Trash2 } from "lucide-react";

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

function AdminRolesPage() {
  const queryClient = useQueryClient();
  const [selectedRole, setSelectedRole] = useState<string | null>(null);
  const [roleName, setRoleName] = useState("");
  const [permissions, setPermissions] = useState<string[]>([]);
  const [search, setSearch] = useState("");
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const rolesQuery = useQuery({ queryKey: ["admin", "roles"], queryFn: listAdminRoles });
  const docTypesQuery = useQuery({ queryKey: ["metadata", "published-doctypes"], queryFn: listDocTypes, staleTime: 60_000 });

  const docTypes = useMemo(() => {
    const items = (docTypesQuery.data ?? []).map((item) => item.definition).filter((item) => item?.name).sort((a, b) => a.name.localeCompare(b.name));
    const term = search.trim().toLowerCase();
    return term ? items.filter((item) => item.name.toLowerCase().includes(term) || item.module.toLowerCase().includes(term)) : items;
  }, [docTypesQuery.data, search]);

  const saveRole = useMutation({
    mutationFn: () => selectedRole ? updateAdminRole(selectedRole, permissions) : createAdminRole(roleName, permissions),
    onSuccess: async (role) => {
      await queryClient.invalidateQueries({ queryKey: ["admin", "roles"] });
      setSelectedRole(role.name);
      setRoleName(role.name);
      setPermissions([...(role.permissions ?? [])]);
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
    setSelectedRole(null); setRoleName(""); setPermissions([]); setSearch(""); setError(""); setSuccess("");
  }
  function editRole(role: AdminRole) {
    setSelectedRole(role.name); setRoleName(role.name); setPermissions([...(role.permissions ?? [])]); setError(""); setSuccess("");
  }
  function toggleGrant(doctype: string, action: string, checked: boolean) {
    const grant = `${doctype}:${action}`;
    setPermissions((current) => checked ? (current.includes(grant) ? current : [...current, grant]) : current.filter((item) => item !== grant));
    setError(""); setSuccess("");
  }

  const knownDocTypes = new Set((docTypesQuery.data ?? []).map((item) => item.definition.name));
  const otherGrants = permissions.filter((grant) => {
    const separator = grant.lastIndexOf(":");
    return separator > 0 && !knownDocTypes.has(grant.slice(0, separator));
  });

  return (
    <div className="workspace-page">
      <WorkspaceHeader eyebrow="ADMINISTRATION / ROLES" title="Roles & permissions"
        description="Create roles and control which actions each role can perform on published DocTypes."
        actions={<Button type="button" variant="secondary" disabled={rolesQuery.isFetching || docTypesQuery.isFetching} onClick={() => { void rolesQuery.refetch(); void docTypesQuery.refetch(); }}><RefreshCw size={13} /> Refresh</Button>}
      />

      <div className="grid min-w-0 grid-cols-1 items-start gap-3 xl:grid-cols-[minmax(220px,0.75fr)_minmax(0,2fr)]">
        <WorkspaceSection className="workspace-form-panel min-w-0">
          <div className="workspace-panel-heading">
            <div><h2><KeyRound size={15} /> Application roles</h2><p>{rolesQuery.data?.length ?? 0} roles</p></div>
            <Button type="button" size="sm" variant="secondary" onClick={resetForm}><Plus size={12} /> New</Button>
          </div>
          {rolesQuery.isLoading ? <p className="metadata-form-state"><LoaderCircle size={14} className="animate-spin" /> Loading roles…</p>
            : rolesQuery.isError ? <p className="metadata-form-error" role="alert">{getApiErrorMessage(rolesQuery.error, "Could not load roles.")}</p>
            : <div className="erp-data-table-container"><table className="erp-data-table">
              <thead><tr><th>Role</th><th>Users</th><th>Grants</th><th /></tr></thead>
              <tbody>
                {(rolesQuery.data ?? []).map((role) => <tr className="erp-data-table-row" key={role.name}>
                  <td className="erp-data-table-cell font-medium">{role.name}</td><td className="erp-data-table-cell tabular-nums">{role.user_count}</td>
                  <td className="erp-data-table-cell tabular-nums">{role.permissions.length}</td>
                  <td className="erp-data-table-cell"><Button type="button" size="sm" variant={selectedRole === role.name ? "default" : "secondary"} onClick={() => editRole(role)}>Edit</Button></td>
                </tr>)}
                {!rolesQuery.data?.length && <tr><td className="erp-data-table-empty" colSpan={4}>No roles found.</td></tr>}
              </tbody>
            </table></div>}
        </WorkspaceSection>

        <WorkspaceSection className="workspace-form-panel min-w-0">
          <div className="workspace-panel-heading">
            <div><h2><ShieldCheck size={15} /> {selectedRole ? `Edit role · ${selectedRole}` : "Create role"}</h2><p>Choose a DocType and select the actions this role can perform.</p></div>
            {selectedRole && <Button type="button" variant="ghost" size="sm" onClick={resetForm}>New role</Button>}
          </div>
          <div className="inline-document-grid admin-roles-form">
            <InlineFormField label="Role name" htmlFor="admin-role-name" required>
              <Input id="admin-role-name" required maxLength={64} disabled={selectedRole !== null} value={roleName} onChange={(event) => setRoleName(event.target.value)} placeholder="e.g. Sales Manager" />
            </InlineFormField>

            <div className="inline-document-wide min-w-0">
              <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                <div><p className="erp-form-field-label">DocType permissions</p><p className="text-xs text-muted-foreground">Each checkbox grants one action on that DocType.</p></div>
                <span className="erp-badge erp-badge--outline">{permissions.length} grants</span>
              </div>
              {docTypesQuery.isLoading ? <p className="metadata-form-state"><LoaderCircle size={14} className="animate-spin" /> Loading published DocTypes…</p>
                : docTypesQuery.isError ? <p className="metadata-form-error" role="alert">{getApiErrorMessage(docTypesQuery.error, "Could not load published DocTypes.")}</p>
                : <>
                  <div className="mb-2 flex items-center gap-2"><Input aria-label="Search DocTypes" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search DocTypes…" className="max-w-xs" /><span className="text-xs text-muted-foreground">{docTypes.length} DocTypes</span></div>
                  <div className="erp-data-table-container max-h-[440px] overflow-auto">
                    <table className="erp-data-table min-w-[720px]">
                      <thead><tr><th className="sticky top-0 z-[1]">DocType</th>{actions.map((item) => <th className="sticky top-0 z-[1] text-center" key={item.key}>{item.label}</th>)}</tr></thead>
                      <tbody>
                        {docTypes.map((doctype) => <tr className="erp-data-table-row" key={doctype.name}>
                          <td className="erp-data-table-cell"><div className="font-medium">{doctype.name}</div><div className="text-[10px] text-muted-foreground">{doctype.module}{doctype.is_child ? " · Child DocType" : ""}</div></td>
                          {actions.map((item) => <td className="erp-data-table-cell text-center" key={item.key}><input type="checkbox" aria-label={`${doctype.name} ${item.label}`} checked={permissions.includes(`${doctype.name}:${item.key}`)} onChange={(event) => toggleGrant(doctype.name, item.key, event.target.checked)} /></td>)}
                        </tr>)}
                        {!docTypes.length && <tr><td className="erp-data-table-empty" colSpan={7}>No published DocTypes match your search.</td></tr>}
                      </tbody>
                    </table>
                  </div>
                </>}
            </div>

            {otherGrants.length > 0 && <div className="inline-document-wide">
              <p className="erp-form-field-label mb-2">Other existing grants</p>
              <div className="flex flex-wrap gap-2 rounded border border-border p-2">{otherGrants.map((grant) => <span key={grant} className="erp-badge erp-badge--outline">{grant}</span>)}</div>
              <p className="mt-1 text-xs text-muted-foreground">Existing grants for resources outside the published DocType list are preserved.</p>
            </div>}

            {error && <p className="auth-error inline-document-wide" role="alert">{error}</p>}
            {success && <p className="account-profile-success inline-document-wide" role="status"><CheckCircle2 size={14} /> {success}</p>}
            <div className="inline-document-wide flex flex-wrap items-center gap-2 border-t border-border pt-3">
              <Button type="button" onClick={() => saveRole.mutate()} disabled={saveRole.isPending || !roleName.trim() || docTypesQuery.isError}>
                {saveRole.isPending ? <LoaderCircle size={14} className="animate-spin" /> : selectedRole ? <Save size={14} /> : <Plus size={14} />}
                {saveRole.isPending ? "Saving…" : selectedRole ? "Save role" : "Create role"}
              </Button>
              {selectedRole && selectedRole !== "Administrator" && <Button type="button" variant="destructive" disabled={removeRole.isPending || (rolesQuery.data?.find((role) => role.name === selectedRole)?.user_count ?? 0) > 0} onClick={() => removeRole.mutate(selectedRole)}>
                {removeRole.isPending ? <LoaderCircle size={13} className="animate-spin" /> : <Trash2 size={13} />} Delete role
              </Button>}
              {selectedRole && selectedRole !== "Administrator" && (rolesQuery.data?.find((role) => role.name === selectedRole)?.user_count ?? 0) > 0 && <span className="text-xs text-muted-foreground">This role is assigned to users and cannot be deleted.</span>}
            </div>
          </div>
        </WorkspaceSection>
      </div>
    </div>
  );
}
