import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { Save, Workflow } from "lucide-react";

import { getWorkflowPermissions, listPermissionRoles, listPublishedDocTypes, saveWorkflowPermissions, type WorkflowPermission } from "../api";
import { Button } from "../components/ui/button";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/workflow-permissions")({ component: WorkflowPermissionsPage });

function WorkflowPermissionsPage() {
  const client = useQueryClient();
  const [doctype, setDoctype] = useState("");
  const [role, setRole] = useState("Administrator");
  const [draft, setDraft] = useState<WorkflowPermission[]>([]);
  const [dirty, setDirty] = useState(false);
  const roles = useQuery({ queryKey: ["security-roles"], queryFn: listPermissionRoles });
  const doctypes = useQuery({ queryKey: ["security-doctypes"], queryFn: listPublishedDocTypes });
  const selected = doctypes.data?.find((item) => item.definition.name === doctype);
  const workflow = selected?.definition.workflow;
  const saved = useQuery({
    queryKey: ["workflow-permissions", doctype],
    queryFn: () => getWorkflowPermissions(doctype),
    enabled: !!doctype,
  });

  useEffect(() => {
    if (roles.data && !roles.data.includes(role)) setRole(roles.data[0] ?? "");
  }, [roles.data, role]);

  useEffect(() => {
    if (!doctype && doctypes.data?.length) {
      const first = doctypes.data.find((item) => item.definition.workflow)?.definition.name;
      if (first) setDoctype(first);
    }
  }, [doctype, doctypes.data]);

  useEffect(() => {
    if (saved.data) {
      setDraft(saved.data);
      setDirty(false);
    }
  }, [saved.data]);

  const transitions = useMemo(() => workflow?.transitions ?? [], [workflow]);
  const save = useMutation({
    mutationFn: () => saveWorkflowPermissions(doctype, draft),
    onSuccess: async () => {
      setDirty(false);
      await client.invalidateQueries({ queryKey: ["workflow-permissions", doctype] });
    },
  });

  function toggle(action: string, checked: boolean) {
    setDraft((current) => {
      const withoutRole = current.filter((item) => !(item.role === role.trim() && item.transition === action));
      return checked && role.trim()
        ? [...withoutRole, { role: role.trim(), doctype, transition: action }]
        : withoutRole;
    });
    setDirty(true);
  }

  return (
    <div className="workspace-page security-page">
      <WorkspaceHeader
        eyebrow="SECURITY / WORKFLOW CONTROL"
        title="Workflow Permissions"
        description="Assign roles to named transitions. Workflow grants are separate from ordinary Write permission."
        actions={<Button onClick={() => save.mutate()} disabled={!dirty || save.isPending || !doctype || !role.trim() || roles.isLoading || roles.isError}><Save size={14} /> {save.isPending ? "Saving…" : "Save changes"}</Button>}
      />
      <WorkspaceSection className="security-panel">
        <div className="security-toolbar security-workflow-toolbar">
          <label htmlFor="workflow-doctype">DocType</label>
          <select id="workflow-doctype" value={doctype} onChange={(event) => { setDoctype(event.target.value); setDirty(false); }} disabled={doctypes.isLoading}>
            <option value="">Select a DocType</option>
            {doctypes.data?.filter((item) => item.definition.workflow).map((item) => <option key={item.definition.name} value={item.definition.name}>{item.definition.name}</option>)}
          </select>
          <label htmlFor="workflow-role">Role</label>
          <select id="workflow-role" value={role} onChange={(event) => setRole(event.target.value)}>
            <option value="">Select a role</option>
            {roles.data?.map((item) => <option key={item} value={item}>{item}</option>)}
          </select>
          <span className={dirty ? "security-dirty" : "security-clean"}>{dirty ? "Unsaved changes" : "All changes saved"}</span>
        </div>
        {roles.isLoading || doctypes.isLoading || saved.isLoading ? <p className="security-empty">Loading workflow…</p> : null}
        {roles.isError || doctypes.isError || saved.isError ? <p className="security-error">{roles.error?.message ?? doctypes.error?.message ?? saved.error?.message}</p> : null}
        {workflow && transitions.length ? (
          <div className="security-table-wrap">
            <table className="security-table workflow-security-table">
              <thead><tr><th>From state</th><th>Action</th><th>To state</th><th>Allow role</th></tr></thead>
              <tbody>
                {transitions.map((transition, index) => {
                  const assigned = draft.some((item) => item.role === role.trim() && item.transition === transition.action);
                  return <tr key={`${transition.from}-${transition.action}-${index}`}>
                    <td>{transition.from}</td><td><strong>{transition.action}</strong></td><td>{transition.to}</td>
                    <td><input type="checkbox" aria-label={`Allow ${role} to ${transition.action}`} checked={assigned} onChange={(event) => toggle(transition.action, event.target.checked)} disabled={!role} /></td>
                  </tr>;
                })}
              </tbody>
            </table>
          </div>
        ) : !doctypes.isLoading ? <p className="security-empty"><Workflow size={18} /> Select a DocType that defines workflow transitions.</p> : null}
        {draft.length ? <p className="security-assignment-count">{draft.length} role-transition assignment(s) configured for this DocType.</p> : null}
        {save.isError ? <p className="security-error">{save.error.message}</p> : null}
        {save.isSuccess && !dirty ? <p className="security-success">Workflow permissions saved.</p> : null}
      </WorkspaceSection>
    </div>
  );
}
