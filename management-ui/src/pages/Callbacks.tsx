import { useState, useEffect } from 'react';
import { api } from '../services/api';
import type { CallbackMapping } from '../types/api';
import Modal from '../components/Modal';
import '../components/Table.css';

export default function Callbacks() {
  const [callbacks, setCallbacks] = useState<CallbackMapping[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  // Modal states
  const [showAddModal, setShowAddModal] = useState(false);
  const [showEditModal, setShowEditModal] = useState(false);
  const [showDeleteModal, setShowDeleteModal] = useState(false);
  const [selectedCallback, setSelectedCallback] = useState<CallbackMapping | null>(null);

  // Form states
  const [formData, setFormData] = useState({ client_id: '', callback_url: '' });
  const [formErrors, setFormErrors] = useState({ client_id: '', callback_url: '' });

  const fetchCallbacks = async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await api.getCallbacks();
      setCallbacks(data.callbacks);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch callbacks');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchCallbacks();
  }, []);

  const validateForm = () => {
    const errors = { client_id: '', callback_url: '' };
    let isValid = true;

    if (!formData.client_id.trim()) {
      errors.client_id = 'Client ID is required';
      isValid = false;
    }

    if (!formData.callback_url.trim()) {
      errors.callback_url = 'Callback URL is required';
      isValid = false;
    } else if (!formData.callback_url.startsWith('http://') && !formData.callback_url.startsWith('https://')) {
      errors.callback_url = 'Callback URL must start with http:// or https://';
      isValid = false;
    }

    setFormErrors(errors);
    return isValid;
  };

  const showSuccessMessage = (message: string) => {
    setSuccess(message);
    setTimeout(() => setSuccess(null), 3000);
  };

  const handleAdd = () => {
    setFormData({ client_id: '', callback_url: '' });
    setFormErrors({ client_id: '', callback_url: '' });
    setShowAddModal(true);
  };

  const handleEdit = (callback: CallbackMapping) => {
    setSelectedCallback(callback);
    setFormData({ client_id: callback.client_id, callback_url: callback.callback_url });
    setFormErrors({ client_id: '', callback_url: '' });
    setShowEditModal(true);
  };

  const handleDelete = (callback: CallbackMapping) => {
    setSelectedCallback(callback);
    setShowDeleteModal(true);
  };

  const submitAdd = async () => {
    if (!validateForm()) return;

    try {
      await api.createCallback(formData);
      await fetchCallbacks();
      setShowAddModal(false);
      showSuccessMessage('Callback mapping added successfully');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add callback');
    }
  };

  const submitEdit = async () => {
    if (!selectedCallback) return;
    if (!formData.callback_url.trim()) {
      setFormErrors({ ...formErrors, callback_url: 'Callback URL is required' });
      return;
    }

    try {
      await api.updateCallback(selectedCallback.client_id, formData.callback_url);
      await fetchCallbacks();
      setShowEditModal(false);
      showSuccessMessage('Callback mapping updated successfully');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update callback');
    }
  };

  const submitDelete = async () => {
    if (!selectedCallback) return;

    try {
      await api.deleteCallback(selectedCallback.client_id);
      await fetchCallbacks();
      setShowDeleteModal(false);
      showSuccessMessage('Callback mapping deleted successfully');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete callback');
    }
  };

  if (loading) {
    return <div className="loading">Loading callback mappings...</div>;
  }

  return (
    <div>
      <div className="page-header">
        <h1>Callback Mappings</h1>
        <button onClick={handleAdd} className="primary">
          + Add New Mapping
        </button>
      </div>

      {error && <div className="error">Error: {error}</div>}
      {success && <div className="success">{success}</div>}

      <table>
        <thead>
          <tr>
            <th>Client ID</th>
            <th>Callback URL</th>
            <th style={{ width: '150px' }}>Actions</th>
          </tr>
        </thead>
        <tbody>
          {callbacks.map((callback) => (
            <tr key={callback.client_id}>
              <td>{callback.client_id}</td>
              <td>{callback.callback_url}</td>
              <td>
                <div className="actions">
                  <button onClick={() => handleEdit(callback)} className="secondary">
                    ✏️ Edit
                  </button>
                  <button onClick={() => handleDelete(callback)} className="danger">
                    🗑️ Delete
                  </button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {/* Add Modal */}
      <Modal isOpen={showAddModal} onClose={() => setShowAddModal(false)} title="Add New Callback Mapping">
        <div className="form-group">
          <label>Client ID:</label>
          <input
            type="text"
            value={formData.client_id}
            onChange={(e) => setFormData({ ...formData, client_id: e.target.value })}
            placeholder="e.g., ping-4"
          />
          {formErrors.client_id && <div className="error-message">{formErrors.client_id}</div>}
        </div>

        <div className="form-group">
          <label>Callback URL:</label>
          <input
            type="text"
            value={formData.callback_url}
            onChange={(e) => setFormData({ ...formData, callback_url: e.target.value })}
            placeholder="e.g., http://ping-4:9003/callback"
          />
          {formErrors.callback_url && <div className="error-message">{formErrors.callback_url}</div>}
        </div>

        <div className="modal-actions">
          <button onClick={() => setShowAddModal(false)} className="secondary">
            Cancel
          </button>
          <button onClick={submitAdd} className="primary">
            Add Mapping
          </button>
        </div>
      </Modal>

      {/* Edit Modal */}
      <Modal isOpen={showEditModal} onClose={() => setShowEditModal(false)} title="Edit Callback Mapping">
        <div className="form-group">
          <label>Client ID: (read-only)</label>
          <input type="text" value={formData.client_id} disabled />
        </div>

        <div className="form-group">
          <label>Callback URL:</label>
          <input
            type="text"
            value={formData.callback_url}
            onChange={(e) => setFormData({ ...formData, callback_url: e.target.value })}
            placeholder="e.g., http://ping-1:9000/callback"
          />
          {formErrors.callback_url && <div className="error-message">{formErrors.callback_url}</div>}
        </div>

        <div className="modal-actions">
          <button onClick={() => setShowEditModal(false)} className="secondary">
            Cancel
          </button>
          <button onClick={submitEdit} className="primary">
            Save Changes
          </button>
        </div>
      </Modal>

      {/* Delete Confirmation Modal */}
      <Modal isOpen={showDeleteModal} onClose={() => setShowDeleteModal(false)} title="Confirm Delete">
        <div className="confirm-message">
          Are you sure you want to delete the callback mapping for:
          <strong>Client ID: {selectedCallback?.client_id}</strong>
          This action cannot be undone.
        </div>

        <div className="modal-actions">
          <button onClick={() => setShowDeleteModal(false)} className="secondary">
            Cancel
          </button>
          <button onClick={submitDelete} className="danger">
            Delete
          </button>
        </div>
      </Modal>
    </div>
  );
}
