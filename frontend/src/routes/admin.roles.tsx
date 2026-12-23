import { useState, type FormEvent } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, KeyRound, LoaderCircle, Plus, RefreshCw, Save, ShieldCheck, Trash2, X } from "lucide-react";

import {
  createAdminRole,
  deleteAdminRole,
  listAdminRoles,
  updateAdminRole,
  type AdminRole,
} from "../api/auth";
import { getApiErrorMessage } from "../api/client";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/admin/roles")({
  component: AdminRolesPage,
});

const actions = ["read", "create", "update", "delete", "submit", "cancel"];

function AdminRolesPage() {
  const queryClient = useQueryClient();
  const [selectedRole, setSelectedRole] = useState<string | null>(null);
  const [roleName, setRoleName] = useState("");
  const [permissions, setPermissions] = useState<string[]>([]);
  const [resource, setResource] = useState("");
  const [action, setAction] = useState("read");
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const rolesQuery = useQuery({ queryKey: ["admin", "roles"], queryFn: listAdminRoles });
  const saveRole = useMutation({
    mutationFn: () => selectedRole
      ? updateAdminRole(selectedRole, permissions)
      : createAdminRole(roleName, permissions),
    onSuccess: async (role) => {
      await queryClient.invalidateQueries({ queryKey: ["admin", "roles"] });
      setSelectedRole(role.name);
      setRoleName(role.name);
      setPermissions([...role.permissions]);
      setError("");
      setSuccess(`Saved role ${role.name}.`);
    },
    onError: (cause) => {
      setError(getApiErrorMessage(cause, "Could not save the role."));
      setSuccess("");
    },
  });
  const removeRole = useMutation({
    mutationFn: deleteAdminRole,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["admin", "roles"] });
      resetForm();
      setSuccess("Role deleted.");
    },
    onError: (cause) => setError(getApiErrorMessage(cause, "Could not delete the role.")),
  });

  function editRole(role: AdminRole) {
    setSelectedRole(role.name);
    setRoleName(role.name);
    setPermissions([...role.permissions]);
    setError("");
    setSuccess("");
  }

  function resetForm() {
    setSelectedRole(null);
    setRoleName("");
    setPermissions([]);
    setResource("");
    setAction("read");
    setError("");
  }

  function addPermission(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const grant = `${resource.trim()}:${action}`;
    if (!resource.trim() || permissions.includes(grant)) return;
    setPermissions((current) => [...current, grant]);
    setResource("");
  }

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="ADMINISTRATION / ROLES"
        title="Roles & permissions"
        description="Define role grants and control which document actions users can perform."
        actions={
          <Button type="button" variant="secondary" disabled={rolesQuery.isFetching} onClick={() => void rolesQuery.refetch()}>
            <RefreshCw size={13} /> Refresh
          </Button>
        }
      />

      <WorkspaceSection className="workspace-form-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2><ShieldCheck size={15} /> {selectedRole ? `Edit role · ${selectedRole}` : "Create role"}</h2>
            <p>Grants use the Resource:action format, for example SalesInvoice:read.</p>
          </div>
          {selectedRole && <Button type="button" variant="ghost" size="sm" onClick={resetForm}>New role</Button>}
        </div>

        <form className="grid grid-cols-1 gap-3 md:grid-cols-3" onSubmit={(event) => { event.preventDefault(); saveRole.mutate(); }}>
          <label className="erp-form-field md:col-span-1">
            <span className="erp-form-field-label">Role name</span>
            <Input required maxLength={64} disabled={selectedRole !== null} value={roleName} onChange={(event) => setRoleName(event.target.value)} placeholder="e.g. Sales Manager" />
          </label>
          <div className="md:col-span-2">
            <span className="erp-form-field-label">Add permission grant</span>
            <form className="mt-1 flex flex-wrap items-end gap-2" onSubmit={addPermission}>
              <label className="erp-form-field min-w-[180px] flex-1">
                <span className="text-xs text-muted-foreground">Resource</span>
                <Input value={resource} onChange={(event) => setResource(event.target.value)} placeholder="SalesInvoice" />
              </label>
              <label className="erp-form-field w-32">
                <span className="text-xs text-muted-foreground">Action</span>
                <select className="erp-input" value={action} onChange={(event) => setAction(event.target.value)}>
                  {actions.map((item) => <option key={item} value={item}>{item}</option>)}
                </select>
              </label>
              <Button type="submit" variant="secondary" disabled={!resource.trim()}><Plus size={13} /> Add</Button>
            </form>
          </div>

          <div className="md:col-span-3">
            <p className="erp-form-field-label mb-2">Permission grants ({permissions.length})</p>
            <div className="flex min-h-10 flex-wrap gap-1.5 rounded border border-border bg-muted/20 p-2">
              {permissions.map((grant) => (
                <span key={grant} className="erp-badge erp-badge--outline inline-flex items-center gap-1">
                  {grant}
                  <button type="button" aria-label={`Remove ${grant}`} onClick={() => setPermissions((current) => current.filter((item) => item !== grant))}><X size={11} /></button>
                </span>
              ))}
              {!permissions.length && <span className="text-xs text-muted-foreground">No grants assigned.</span>}
            </div>
          </div>
          {error && <p className="auth-error md:col-span-3" role="alert">{error}</p>}
          {success && <p className="account-profile-success md:col-span-3" role="status"><CheckCircle2 size={14} /> {success}</p>}
          <div className="flex gap-2 md:col-span-3">
            <Button type="submit" disabled={saveRole.isPending || !roleName.trim()}>
              {saveRole.isPending ? <LoaderCircle size={14} className="animate-spin" /> : selectedRole ? <Save size={14} /> : <Plus size={14} />}
              {saveRole.isPending ? "Saving…" : selectedRole ? "Save permissions" : "Create role"}
            </Button>
            {selectedRole && selectedRole !== "Administrator" && (
              <Button type="button" variant="destructive" disabled={removeRole.isPending || (rolesQuery.data?.find((role) => role.name === selectedRole)?.user_count ?? 0) > 0} onClick={() => removeRole.mutate(selectedRole)}>
                <Trash2 size={13} /> Delete role
              </Button>
            )}
          </div>
        </form>
      </WorkspaceSection>

      <WorkspaceSection className="workspace-form-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2><KeyRound size={15} /> Application roles</h2>
            <p>{rolesQuery.data?.length ?? 0} roles</p>
          </div>
        </div>
        {rolesQuery.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={14} className="animate-spin" /> Loading roles…</p>
        ) : rolesQuery.isError ? (
          <p className="metadata-form-error" role="alert">{getApiErrorMessage(rolesQuery.error, "Could not load roles.")}</p>
        ) : (
          <div className="erp-data-table-container">
            <table className="erp-data-table">
              <thead><tr><th>Role</th><th>Users</th><th>Permission grants</th><th>Action</th></tr></thead>
              <tbody>
                {(rolesQuery.data ?? []).map((role) => (
                  <tr className="erp-data-table-row" key={role.name}>
                    <td className="erp-data-table-cell font-medium">{role.name}</td>
                    <td className="erp-data-table-cell">{role.user_count}</td>
                    <td className="erp-data-table-cell">{role.permissions.length}</td>
                    <td className="erp-data-table-cell"><Button type="button" size="sm" variant="secondary" onClick={() => editRole(role)}><ShieldCheck size={12} /> Edit</Button></td>
                  </tr>
                ))}
                {!rolesQuery.data?.length && <tr><td className="erp-data-table-empty" colSpan={4}>No roles found.</td></tr>}
              </tbody>
            </table>
          </div>
        )}
      </WorkspaceSection>
    </div>
  );
}
