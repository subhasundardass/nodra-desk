import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { Save, ShieldCheck } from "lucide-react";

import { getRolePermissions, listPermissionRoles, listPublishedDocTypes, saveRolePermissions, type RolePermission } from "../api";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/role-permissions")({ component: RolePermissionsPage });

const actions = [
  ["read", "Read"], ["create", "Create"], ["write", "Write"],
  ["delete", "Delete"], ["submit", "Submit"], ["cancel", "Cancel"],
] as const;

function RolePermissionsPage() {
  const [role, setRole] = useState("Administrator");
  const [draft, setDraft] = useState<Record<string, RolePermission>>({});
  const [dirty, setDirty] = useState(false);
  const [searchTerm, setSearchTerm] = useState("");
  const [moduleFilter, setModuleFilter] = useState("");
  const client = useQueryClient();
  const roles = useQuery({ queryKey: ["security-roles"], queryFn: listPermissionRoles });
  const doctypes = useQuery({ queryKey: ["security-doctypes"], queryFn: listPublishedDocTypes });
  const saved = useQuery({
    queryKey: ["role-permissions", role],
    queryFn: () => getRolePermissions(role),
    enabled: !!role.trim(),
  });

  useEffect(() => {
    if (roles.data && !roles.data.includes(role)) setRole(roles.data[0] ?? "");
  }, [roles.data, role]);

  useEffect(() => {
    if (!doctypes.data || !saved.data) return;
    const byName = new Map(saved.data.map((permission) => [permission.doctype, permission]));
    const next: Record<string, RolePermission> = {};
    for (const item of doctypes.data) {
      const definition = item.definition;
      if (!definition?.name) continue;
      next[definition.name] = byName.get(definition.name) ?? {
        role, doctype: definition.name, read: false, create: false,
        write: false, delete: false, submit: false, cancel: false,
      };
    }
    setDraft(next);
    setDirty(false);
  }, [role, doctypes.data, saved.data]);

  const allRows = useMemo(() => Object.values(draft).sort((a, b) => a.doctype.localeCompare(b.doctype)), [draft]);
  const modules = useMemo(() => [...new Set((doctypes.data ?? []).map((item) => item.definition.module).filter(Boolean))].sort(), [doctypes.data]);
  const rows = useMemo(() => Object.values(draft)
    .filter((permission) => {
      const module = doctypes.data?.find((item) => item.definition.name === permission.doctype)?.definition.module ?? "";
      const matchesModule = !moduleFilter || module === moduleFilter;
      const matchesSearch = !searchTerm.trim() || permission.doctype.toLowerCase().includes(searchTerm.trim().toLowerCase()) || module.toLowerCase().includes(searchTerm.trim().toLowerCase());
      return matchesModule && matchesSearch;
    })
    .sort((a, b) => {
      const moduleA = doctypes.data?.find((item) => item.definition.name === a.doctype)?.definition.module ?? "";
      const moduleB = doctypes.data?.find((item) => item.definition.name === b.doctype)?.definition.module ?? "";
      return moduleA.localeCompare(moduleB) || a.doctype.localeCompare(b.doctype);
    }), [draft, doctypes.data, moduleFilter, searchTerm]);
  const save = useMutation({
    mutationFn: () => saveRolePermissions(role.trim(), allRows),
    onSuccess: async () => {
      setDirty(false);
      await client.invalidateQueries({ queryKey: ["role-permissions", role] });
    },
  });

  function toggle(doctype: string, action: keyof RolePermission, checked: boolean) {
    setDraft((current) => ({
      ...current,
      [doctype]: { ...current[doctype], [action]: checked },
    }));
    setDirty(true);
  }

  return (
    <div className="workspace-page security-page">
      <WorkspaceHeader
        eyebrow="SECURITY / ACCESS CONTROL"
        title="Role Permissions"
        description="Grant explicit DocType actions to a role. Unchecked actions remain denied."
        actions={
          <Button onClick={() => save.mutate()} disabled={!dirty || save.isPending || !role.trim() || roles.isLoading || roles.isError}>
            <Save size={14} /> {save.isPending ? "Saving…" : "Save changes"}
          </Button>
        }
      />
      <WorkspaceSection className="security-panel">
        <div className="security-toolbar">
          <label htmlFor="permission-role">Role</label>
          <select id="permission-role" value={role} onChange={(event) => setRole(event.target.value)}>
            <option value="">Select a role</option>
            {roles.data?.map((item) => <option key={item} value={item}>{item}</option>)}
          </select>
          <Input aria-label="Search DocTypes" value={searchTerm} onChange={(event) => setSearchTerm(event.target.value)} placeholder="Search DocTypes…" />
          <select aria-label="Filter by module" value={moduleFilter} onChange={(event) => setModuleFilter(event.target.value)}>
            <option value="">All modules</option>
            {modules.map((item) => <option key={item} value={item}>{item}</option>)}
          </select>
          <span className={dirty ? "security-dirty" : "security-clean"}>{dirty ? "Unsaved changes" : "All changes saved"}</span>
        </div>
        {roles.isLoading || doctypes.isLoading || saved.isLoading ? <p className="security-empty">Loading permissions…</p> : null}
        {roles.isError || doctypes.isError || saved.isError ? <p className="security-error">{roles.error?.message ?? doctypes.error?.message ?? saved.error?.message}</p> : null}
        {rows.length > 0 ? (
          <div className="security-table-wrap">
            <table className="security-table">
              <thead><tr><th>DocType</th>{actions.map(([key, label]) => <th key={key}>{label}</th>)}</tr></thead>
              <tbody>
                {rows.map((permission) => (
                  <tr key={permission.doctype}>
                    <th scope="row"><span>{permission.doctype}</span><small>{doctypes.data?.find((item) => item.definition.name === permission.doctype)?.definition.module}</small></th>
                    {actions.map(([key]) => (
                      <td key={key}>
                        <input aria-label={`${permission.doctype} ${key}`} type="checkbox" checked={permission[key]} onChange={(event) => toggle(permission.doctype, key, event.target.checked)} />
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : !doctypes.isLoading && <p className="security-empty"><ShieldCheck size={18} /> No published DocTypes found.</p>}
        {save.isError ? <p className="security-error">{save.error.message}</p> : null}
        {save.isSuccess && !dirty ? <p className="security-success">Permissions saved.</p> : null}
      </WorkspaceSection>
    </div>
  );
}
