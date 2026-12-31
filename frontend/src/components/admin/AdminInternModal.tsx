"use client";

import React, { useState, useEffect } from "react";
import {
  X,
  User,
  Mail,
  Lock,
  School,
  BookOpen,
  Phone,
  Calendar,
  UserCheck,
  AlertCircle,
  Save,
  ShieldCheck,
} from "lucide-react";
import { api } from "@/lib/api";
import { getErrorMessage, getTodayWITA } from "@/lib/date";

export interface MentorOption {
  user_id: string;
  name: string;
  email: string;
}

export interface InternFormData {
  id: string;
  user_id: string;
  name: string;
  email: string;
  university: string;
  major: string;
  phone?: string;
  supervisor_id?: string;
  start_date: string;
  end_date: string;
  status: string;
}

interface AdminInternModalProps {
  isOpen: boolean;
  mode: "create" | "edit";
  internData?: InternFormData | null;
  mentorsList: MentorOption[];
  onClose: () => void;
  onSuccess: () => void;
}

export function AdminInternModal({
  isOpen,
  mode,
  internData,
  mentorsList,
  onClose,
  onSuccess,
}: AdminInternModalProps) {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [university, setUniversity] = useState("");
  const [major, setMajor] = useState("");
  const [phone, setPhone] = useState("");
  const [supervisorId, setSupervisorId] = useState("");
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [status, setStatus] = useState<"active" | "completed" | "inactive">("active");

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!isOpen) return;

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };

    const rafId = requestAnimationFrame(() => {
      setError(null);
      setPassword("");
      if (mode === "edit" && internData) {
        setName(internData.name || "");
        setEmail(internData.email || "");
        setUniversity(internData.university || "");
        setMajor(internData.major || "");
        setPhone(internData.phone || "");
        setSupervisorId(internData.supervisor_id || "");
        setStartDate(internData.start_date || "");
        setEndDate(internData.end_date || "");
        const st = internData.status;
        setStatus(st === "completed" || st === "inactive" ? st : "active");
      } else {
        const today = getTodayWITA();
        setName("");
        setEmail("");
        setUniversity("");
        setMajor("");
        setPhone("");
        setSupervisorId("");
        setStartDate(today);
        setEndDate(today);
        setStatus("active");
      }
    });

    window.addEventListener("keydown", handleKeyDown);
    return () => {
      cancelAnimationFrame(rafId);
      window.removeEventListener("keydown", handleKeyDown);
    };
  }, [isOpen, mode, internData, onClose]);

  if (!isOpen) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    const trimmedName = name.trim();
    const trimmedEmail = email.trim().toLowerCase();
    const trimmedUniversity = university.trim();
    const trimmedMajor = major.trim();

    if (!trimmedName || !trimmedEmail || !trimmedUniversity || !trimmedMajor) {
      setError("Nama, email, universitas, dan jurusan/posisi wajib diisi.");
      return;
    }

    if (!trimmedEmail.includes("@") || !trimmedEmail.includes(".")) {
      setError("Format alamat email tidak valid.");
      return;
    }

    if (mode === "create" && password.length < 6) {
      setError("Kata sandi minimal 6 karakter.");
      return;
    }

    if (mode === "edit" && password.trim() !== "" && password.length < 6) {
      setError("Kata sandi baru minimal 6 karakter.");
      return;
    }

    if (!startDate || !endDate) {
      setError("Tanggal mulai dan tanggal selesai magang wajib diisi.");
      return;
    }

    if (endDate < startDate) {
      setError("Tanggal selesai tidak boleh lebih awal dari tanggal mulai.");
      return;
    }

    try {
      setLoading(true);

      const basePayload = {
        name: trimmedName,
        email: trimmedEmail,
        university: trimmedUniversity,
        major: trimmedMajor,
        phone: phone.trim() || undefined,
        supervisor_id: supervisorId || undefined,
        start_date: startDate,
        end_date: endDate,
        status,
      };

      if (mode === "create") {
        const res = await api.post("/admin/interns", {
          ...basePayload,
          password,
        });
        if (!res.success) {
          throw new Error(res.message || "Gagal menambahkan peserta magang");
        }
      } else if (internData) {
        const res = await api.put(`/admin/interns/${internData.id}`, {
          ...basePayload,
          ...(password.trim() !== "" ? { password } : {}),
        });
        if (!res.success) {
          throw new Error(res.message || "Gagal memperbarui data peserta magang");
        }
      }

      onSuccess();
      onClose();
    } catch (err: unknown) {
      setError(getErrorMessage(err, "Terjadi kesalahan saat menyimpan data peserta magang"));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-60 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-xs animate-in fade-in duration-150"
      role="dialog"
      aria-modal="true"
      aria-labelledby="admin-intern-modal-title"
    >
      <div className="relative w-full max-w-xl bg-white border border-slate-200 rounded-2xl overflow-hidden shadow-2xl text-slate-900 flex flex-col max-h-[92vh]">
        {/* Header */}
        <div className="p-4 sm:p-5 border-b border-slate-100 flex items-center justify-between bg-slate-50/90">
          <div className="flex items-center gap-3">
            <div
              className={`w-10 h-10 rounded-xl flex items-center justify-center text-white font-bold shadow-xs ${
                mode === "create"
                  ? "bg-gradient-to-br from-indigo-600 to-indigo-800"
                  : "bg-gradient-to-br from-purple-600 to-indigo-900"
              }`}
            >
              <ShieldCheck size={20} />
            </div>
            <div>
              <h2 id="admin-intern-modal-title" className="text-base font-bold text-slate-900">
                {mode === "create" ? "Tambah Peserta Magang Baru" : "Edit Informasi Peserta Magang"}
              </h2>
              <p className="text-xs text-slate-500">
                {mode === "create"
                  ? "Buat akun sekaligus profil magang peserta"
                  : `Perbarui data profil ${internData?.name || ""}`}
              </p>
            </div>
          </div>

          <button
            type="button"
            onClick={onClose}
            aria-label="Tutup"
            className="p-1.5 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-200/60 transition-colors"
          >
            <X size={16} />
          </button>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit} className="p-4 sm:p-6 overflow-y-auto flex-1 space-y-4">
          {error && (
            <div className="bg-rose-50 border border-rose-200 text-rose-700 p-3 rounded-xl text-xs flex items-start gap-2">
              <AlertCircle size={15} className="shrink-0 mt-0.5" />
              <span>{error}</span>
            </div>
          )}

          {/* Nama Lengkap */}
          <div>
            <label className="block text-xs font-bold text-slate-700 mb-1.5">
              Nama Lengkap <span className="text-rose-500">*</span>
            </label>
            <div className="relative">
              <User size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
              <input
                type="text"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Contoh: Andi Sulastri Malik"
                required
                className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-slate-900 focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
              />
            </div>
          </div>

          {/* Email & Password */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-bold text-slate-700 mb-1.5">
                Email <span className="text-rose-500">*</span>
              </label>
              <div className="relative">
                <Mail size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
                <input
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="nama@email.com"
                  required
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-slate-900 focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs font-bold text-slate-700 mb-1.5">
                {mode === "create" ? (
                  <>
                    Kata Sandi <span className="text-rose-500">*</span>
                  </>
                ) : (
                  "Kata Sandi Baru (Opsional)"
                )}
              </label>
              <div className="relative">
                <Lock size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
                <input
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder={mode === "create" ? "Min. 6 karakter" : "Kosongkan jika tetap"}
                  required={mode === "create"}
                  minLength={6}
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-slate-900 focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
                />
              </div>
            </div>
          </div>

          {/* University & Major */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-bold text-slate-700 mb-1.5">
                Universitas / Sekolah <span className="text-rose-500">*</span>
              </label>
              <div className="relative">
                <School size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
                <input
                  type="text"
                  value={university}
                  onChange={(e) => setUniversity(e.target.value)}
                  placeholder="Contoh: Universitas Negeri Makassar"
                  required
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-slate-900 focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs font-bold text-slate-700 mb-1.5">
                Jurusan / Posisi <span className="text-rose-500">*</span>
              </label>
              <div className="relative">
                <BookOpen size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
                <input
                  type="text"
                  value={major}
                  onChange={(e) => setMajor(e.target.value)}
                  placeholder="Akuntansi (Asisten Pengelola Keuangan)"
                  required
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-slate-900 focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
                />
              </div>
            </div>
          </div>

          {/* Phone & Supervisor */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-bold text-slate-700 mb-1.5">
                Nomor HP / WhatsApp
              </label>
              <div className="relative">
                <Phone size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
                <input
                  type="tel"
                  value={phone}
                  onChange={(e) => setPhone(e.target.value)}
                  placeholder="081234567890"
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-slate-900 focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs font-bold text-slate-700 mb-1.5">
                Pembimbing / Mentor
              </label>
              <div className="relative">
                <UserCheck size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
                <select
                  value={supervisorId}
                  onChange={(e) => setSupervisorId(e.target.value)}
                  className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3 py-2 text-xs text-slate-800 font-medium focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
                >
                  <option value="">-- Belum Ditentukan --</option>
                  {mentorsList.map((m) => (
                    <option key={m.user_id} value={m.user_id}>
                      {m.name} ({m.email})
                    </option>
                  ))}
                </select>
              </div>
            </div>
          </div>

          {/* Start Date & End Date */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-bold text-slate-700 mb-1.5 flex items-center gap-1.5">
                <Calendar size={12} className="text-purple-600" />
                Tanggal Mulai <span className="text-rose-500">*</span>
              </label>
              <input
                type="date"
                value={startDate}
                onChange={(e) => setStartDate(e.target.value)}
                required
                className="w-full bg-slate-50 border border-slate-200 rounded-xl px-3 py-2 text-xs text-slate-800 font-medium focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
              />
            </div>

            <div>
              <label className="block text-xs font-bold text-slate-700 mb-1.5 flex items-center gap-1.5">
                <Calendar size={12} className="text-purple-600" />
                Tanggal Selesai <span className="text-rose-500">*</span>
              </label>
              <input
                type="date"
                value={endDate}
                onChange={(e) => setEndDate(e.target.value)}
                required
                className="w-full bg-slate-50 border border-slate-200 rounded-xl px-3 py-2 text-xs text-slate-800 font-medium focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
              />
            </div>
          </div>

          {/* Status */}
          <div>
            <label className="block text-xs font-bold text-slate-700 mb-1.5">
              Status Peserta <span className="text-rose-500">*</span>
            </label>
            <select
              value={status}
              onChange={(e) => setStatus(e.target.value as "active" | "completed" | "inactive")}
              className="w-full bg-slate-50 border border-slate-200 rounded-xl px-3 py-2 text-xs text-slate-800 font-bold focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15"
            >
              <option value="active">Aktif (Active)</option>
              <option value="completed">Selesai Magang (Completed)</option>
              <option value="inactive">Nonaktif (Inactive)</option>
            </select>
          </div>

          {/* Submit */}
          <div className="pt-3 border-t border-slate-100 flex items-center justify-end gap-2.5">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 rounded-xl border border-slate-200 text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={loading}
              className="px-5 py-2 rounded-xl bg-slate-900 hover:bg-purple-700 text-white text-xs font-bold shadow-xs active:scale-[0.98] transition-all flex items-center gap-1.5 disabled:opacity-50"
            >
              <Save size={14} />
              <span>
                {loading
                  ? "Menyimpan..."
                  : mode === "create"
                  ? "Simpan Peserta Baru"
                  : "Simpan Perubahan"}
              </span>
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
