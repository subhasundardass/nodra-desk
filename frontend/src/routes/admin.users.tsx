import { useState, type FormEvent } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, Edit2, LoaderCircle, Plus, RefreshCw, Users } from "lucide-react";

import {
  createAdminUser,
  listAdminRoles,
  listAdminUsers,
  updateAdminUser,
  type AdminUser,
} from "../api/auth";
import { getApiErrorMessage } from "../api/client";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/admin/users")({
  component: AdminUsersPage,
});

type UserForm = {
  name: string;
  email: string;
  password: string;
  phone: string;
  timezone: string;
  language: string;
  profile_image: string;
  active: boolean;
  roles: string[];
};

const emptyForm: UserForm = {
  name: "", email: "", password: "", phone: "", timezone: "UTC",
  language: "en", profile_image: "", active: true, roles: [],
};

function AdminUsersPage() {
  const queryClient = useQueryClient();
  const [form, setForm] = useState<UserForm>(emptyForm);
  const [editingID, setEditingID] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const usersQuery = useQuery({ queryKey: ["admin", "users"], queryFn: listAdminUsers });
  const rolesQuery = useQuery({ queryKey: ["admin", "roles"], queryFn: listAdminRoles });

  const saveUser = useMutation({
    mutationFn: async () => {
      if (editingID !== null) {
        return updateAdminUser({
          user_id: editingID,
          name: form.name,
          email: form.email,
          phone: form.phone,
          timezone: form.timezone,
          language: form.language,
          profile_image: form.profile_image,
          active: form.active,
          roles: form.roles,
        });
      }
      return createAdminUser({
        name: form.name,
        email: form.email,
        password: form.password,
        phone: form.phone,
        timezone: form.timezone,
        language: form.language,
        roles: form.roles,
      });
    },
    onSuccess: async (user) => {
      await queryClient.invalidateQueries({ queryKey: ["admin", "users"] });
      setEditingID(null);
      setForm(emptyForm);
      setError("");
      setSuccess(editingID === null ? `Created ${user.email}.` : `Updated ${user.email}.`);
    },
    onError: (cause) => {
      setError(getApiErrorMessage(cause, "Could not save the user."));
      setSuccess("");
    },
  });

  function editUser(user: AdminUser) {
    setEditingID(user.id);
    setForm({
      name: user.name,
      email: user.email,
      password: "",
      phone: user.phone,
      timezone: user.timezone || "UTC",
      language: user.language || "en",
      profile_image: user.profile_image,
      active: user.active,
      roles: [...user.roles],
    });
    setError("");
    setSuccess("");
  }

  function resetForm() {
    setEditingID(null);
    setForm(emptyForm);
    setError("");
    setSuccess("");
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSuccess("");
    if (form.roles.length === 0) {
      setError("Assign at least one role to the user.");
      return;
    }
    if (editingID === null && form.password.length < 8) {
      setError("The initial password must contain at least 8 characters.");
      return;
    }
    saveUser.mutate();
  }

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="ADMINISTRATION / USERS"
        title="Users"
        description="Create user accounts, assign roles, and control account access."
        actions={
          <Button type="button" variant="secondary" disabled={usersQuery.isFetching} onClick={() => void usersQuery.refetch()}>
            <RefreshCw size={13} /> Refresh
          </Button>
        }
      />

      <WorkspaceSection className="workspace-form-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2><Users size={15} /> {editingID === null ? "Create user" : `Edit user · #${editingID}`}</h2>
            <p>{editingID === null ? "New accounts are active immediately and must have at least one role." : "Update account details, status, and role assignments."}</p>
          </div>
          {editingID !== null && <Button type="button" variant="ghost" size="sm" onClick={resetForm}>Cancel edit</Button>}
        </div>

        <form onSubmit={submit} className="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-3">
          <label className="erp-form-field">
            <span className="erp-form-field-label">Full name</span>
            <Input required maxLength={120} value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} />
          </label>
          <label className="erp-form-field">
            <span className="erp-form-field-label">Email address</span>
            <Input required type="email" value={form.email} onChange={(event) => setForm({ ...form, email: event.target.value })} />
          </label>
          {editingID === null && (
            <label className="erp-form-field">
              <span className="erp-form-field-label">Initial password</span>
              <Input required type="password" minLength={8} value={form.password} onChange={(event) => setForm({ ...form, password: event.target.value })} />
            </label>
          )}
          <label className="erp-form-field">
            <span className="erp-form-field-label">Phone</span>
            <Input value={form.phone} maxLength={32} onChange={(event) => setForm({ ...form, phone: event.target.value })} />
          </label>
          <label className="erp-form-field">
            <span className="erp-form-field-label">Timezone</span>
            <Input required value={form.timezone} placeholder="Asia/Kolkata" onChange={(event) => setForm({ ...form, timezone: event.target.value })} />
          </label>
          <label className="erp-form-field">
            <span className="erp-form-field-label">Language</span>
            <Input required value={form.language} placeholder="en" onChange={(event) => setForm({ ...form, language: event.target.value })} />
          </label>
          {editingID !== null && (
            <label className="erp-form-field">
              <span className="erp-form-field-label">Profile image URL</span>
              <Input type="url" value={form.profile_image} onChange={(event) => setForm({ ...form, profile_image: event.target.value })} />
            </label>
          )}
          <label className="erp-form-field md:col-span-2 xl:col-span-1">
            <span className="erp-form-field-label">Assigned roles</span>
            <select
              multiple
              className="erp-input min-h-[88px] py-1"
              value={form.roles}
              onChange={(event) => setForm({ ...form, roles: Array.from(event.currentTarget.selectedOptions, (option) => option.value) })}
            >
              {(rolesQuery.data ?? []).map((role) => <option key={role.name} value={role.name}>{role.name}</option>)}
            </select>
            <small className="erp-form-field-message">Use Ctrl / Cmd to select multiple roles.</small>
          </label>
          {editingID !== null && (
            <label className="flex items-center gap-2 self-center text-xs font-medium">
              <input type="checkbox" checked={form.active} onChange={(event) => setForm({ ...form, active: event.target.checked })} />
              Account active
            </label>
          )}
          {error && <p className="auth-error md:col-span-2 xl:col-span-3" role="alert">{error}</p>}
          {success && <p className="account-profile-success md:col-span-2 xl:col-span-3" role="status"><CheckCircle2 size={14} /> {success}</p>}
          <div className="flex items-center gap-2 md:col-span-2 xl:col-span-3">
            <Button type="submit" disabled={saveUser.isPending || rolesQuery.isLoading || !form.name.trim() || !form.email.trim() || form.roles.length === 0}>
              {saveUser.isPending ? <LoaderCircle size={14} className="animate-spin" /> : editingID === null ? <Plus size={14} /> : <CheckCircle2 size={14} />}
              {saveUser.isPending ? "Saving…" : editingID === null ? "Create user" : "Save user"}
            </Button>
            {editingID !== null && <Button type="button" variant="secondary" onClick={resetForm}>Reset</Button>}
          </div>
        </form>
      </WorkspaceSection>

      <WorkspaceSection className="workspace-form-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2>User accounts</h2>
            <p>{usersQuery.data?.length ?? 0} accounts</p>
          </div>
        </div>
        {usersQuery.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={14} className="animate-spin" /> Loading users…</p>
        ) : usersQuery.isError ? (
          <p className="metadata-form-error" role="alert">{getApiErrorMessage(usersQuery.error, "Could not load users.")}</p>
        ) : (
          <div className="erp-data-table-container">
            <table className="erp-data-table">
              <thead><tr><th>Name</th><th>Email</th><th>Roles</th><th>Status</th><th>Action</th></tr></thead>
              <tbody>
                {(usersQuery.data ?? []).map((user) => (
                  <tr className="erp-data-table-row" key={user.id}>
                    <td className="erp-data-table-cell font-medium">{user.name || "—"}</td>
                    <td className="erp-data-table-cell">{user.email}</td>
                    <td className="erp-data-table-cell">{user.roles.join(", ") || "—"}</td>
                    <td className="erp-data-table-cell"><span className={user.active ? "erp-badge erp-badge--success" : "erp-badge erp-badge--danger"}>{user.active ? "Active" : "Inactive"}</span></td>
                    <td className="erp-data-table-cell"><Button type="button" size="sm" variant="secondary" onClick={() => editUser(user)}><Edit2 size={12} /> Edit</Button></td>
                  </tr>
                ))}
                {!usersQuery.data?.length && <tr><td className="erp-data-table-empty" colSpan={5}>No user accounts found.</td></tr>}
              </tbody>
            </table>
          </div>
        )}
      </WorkspaceSection>
    </div>
  );
}
