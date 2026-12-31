"use client";

import React, { useState, useEffect, useCallback } from "react";
import {
  ShieldCheck,
  Users,
  Calendar,
  Clock,
  Search,
  Plus,
  RefreshCw,
  Eye,
  Edit2,
  Trash2,
  CheckCircle2,
  AlertCircle,
  Award,
  Layers,
  ChevronLeft,
  ChevronRight,
  School,
  Phone,
  Mail,
  UserCheck,
  History,
  UserPlus,
} from "lucide-react";
import { api } from "@/lib/api";
import { AdminAttendanceModal, UserOption, AttendanceItemToEdit } from "@/components/admin/AdminAttendanceModal";
import { AdminDetailModal } from "@/components/admin/AdminDetailModal";
import { AdminDeleteConfirmModal } from "@/components/admin/AdminDeleteConfirmModal";
import { AdminInternModal, InternFormData } from "@/components/admin/AdminInternModal";
import { InternHistoryModal } from "@/components/mentor/InternHistoryModal";

interface AdminStats {
  total_attendance: number;
  total_hadir: number;
  total_terlambat: number;
  total_izin: number;
  total_sakit: number;
  total_alpha: number;
  total_belum_hadir: number;
  total_interns: number;
  total_mentors: number;
  attendance_rate: number;
}

interface AdminInternItem {
  id: string;
  user_id: string;
  name: string;
  email: string;
  university: string;
  major: string;
  phone?: string;
  supervisor_id?: string;
  supervisor_name?: string;
  start_date: string;
  end_date: string;
  status: string;
  attendance_summary?: {
    hadir: number;
    terlambat: number;
    izin: number;
    sakit: number;
    alpha: number;
    total_working_days: number;
    attendance_rate: number;
  };
}

interface AttendanceRow {
  id: string;
  user_id: string;
  intern_id?: string;
  user_name: string;
  user_email: string;
  user_role: string;
  category: string;
  university?: string;
  major?: string;
  attendance_date: string;
  check_in?: string;
  check_in_latitude?: number;
  check_in_longitude?: number;
  check_in_accuracy?: number;
  check_in_distance?: number;
  check_in_photo_url?: string;
  check_out?: string;
  check_out_latitude?: number;
  check_out_longitude?: number;
  check_out_accuracy?: number;
  check_out_distance?: number;
  check_out_photo_url?: string;
  status: string;
  notes?: string;
  created_at: string;
  updated_at: string;
}

export default function SuperAdminDashboardPage() {
  // Active Top-Level Section Tab
  const [activeTab, setActiveTab] = useState<"attendance" | "interns">("attendance");

  // Stats & Data state
  const [stats, setStats] = useState<AdminStats | null>(null);
  const [attendanceList, setAttendanceList] = useState<AttendanceRow[]>([]);
  const [usersList, setUsersList] = useState<UserOption[]>([]);
  const [internsList, setInternsList] = useState<AdminInternItem[]>([]);
  const [totalRows, setTotalRows] = useState<number>(0);
  const [totalPages, setTotalPages] = useState<number>(1);
  const [loading, setLoading] = useState<boolean>(true);
  const [loadingInterns, setLoadingInterns] = useState<boolean>(false);

  // Filter state (Attendance)
  const [searchQuery, setSearchQuery] = useState<string>("");
  const [debouncedSearch, setDebouncedSearch] = useState<string>("");
  const [selectedDate, setSelectedDate] = useState<string>("");
  const [selectedStatus, setSelectedStatus] = useState<string>("ALL");
  const [selectedCategory, setSelectedCategory] = useState<string>("ALL"); // ALL, intern, mentor
  const [page, setPage] = useState<number>(1);
  const [limit] = useState<number>(50);

  // Filter state (Interns)
  const [internSearch, setInternSearch] = useState<string>("");
  const [internStatusFilter, setInternStatusFilter] = useState<string>("");

  // Modals state
  const [modalMode, setModalMode] = useState<"create" | "edit">("create");
  const [attendanceModalOpen, setAttendanceModalOpen] = useState<boolean>(false);
  const [editingItem, setEditingItem] = useState<AttendanceItemToEdit | null>(null);

  const [detailModalOpen, setDetailModalOpen] = useState<boolean>(false);
  const [selectedAttendanceId, setSelectedAttendanceId] = useState<string | null>(null);

  const [deleteModalOpen, setDeleteModalOpen] = useState<boolean>(false);
  const [itemToDelete, setItemToDelete] = useState<{
    id: string;
    user_name: string;
    category: string;
    attendance_date: string;
    status: string;
  } | null>(null);

  // Intern Management Modals
  const [internModalOpen, setInternModalOpen] = useState<boolean>(false);
  const [internModalMode, setInternModalMode] = useState<"create" | "edit">("create");
  const [editingIntern, setEditingIntern] = useState<InternFormData | null>(null);

  const [historyModalOpen, setHistoryModalOpen] = useState<boolean>(false);
  const [selectedInternId, setSelectedInternId] = useState<string | null>(null);
  const [historyInitialFilter, setHistoryInitialFilter] = useState<string>("ALL");

  // Fetch Stats, Users List & Interns List
  const fetchStatsAndUsers = useCallback(async () => {
    try {
      setLoadingInterns(true);
      const [statsRes, usersRes, internsRes] = await Promise.all([
        api.get<AdminStats>("/admin/dashboard-stats"),
        api.get<UserOption[]>("/admin/users-list"),
        api.get<AdminInternItem[]>("/admin/interns"),
      ]);

      if (statsRes.success && statsRes.data) {
        setStats(statsRes.data);
      }
      if (usersRes.success && usersRes.data) {
        setUsersList(usersRes.data);
      }
      if (internsRes.success && internsRes.data) {
        setInternsList(internsRes.data);
      }
    } catch (err) {
      console.error("Gagal memuat statistik Super Admin:", err);
    } finally {
      setLoadingInterns(false);
    }
  }, []);

  // Debounce search query
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedSearch(searchQuery);
    }, 300);
    return () => clearTimeout(timer);
  }, [searchQuery]);

  // Fetch Attendance Records
  const fetchAttendance = useCallback(async () => {
    try {
      setLoading(true);
      const params = new URLSearchParams();
      if (debouncedSearch) params.append("search", debouncedSearch);
      if (selectedDate) params.append("date", selectedDate);
      if (selectedStatus !== "ALL") params.append("status", selectedStatus);
      if (selectedCategory !== "ALL") params.append("category", selectedCategory);
      params.append("page", String(page));
      params.append("limit", String(limit));

      const res = await api.get<{
        items: AttendanceRow[];
        total_rows: number;
        page: number;
        total_pages: number;
      }>(`/admin/attendance?${params.toString()}`);

      if (res.success && res.data) {
        setAttendanceList(res.data.items || []);
        setTotalRows(res.data.total_rows || 0);
        setTotalPages(res.data.total_pages || 1);
      }
    } catch (err) {
      console.error("Gagal memuat data presensi:", err);
    } finally {
      setLoading(false);
    }
  }, [debouncedSearch, selectedDate, selectedStatus, selectedCategory, page, limit]);

  useEffect(() => {
    const id = requestAnimationFrame(() => {
      void fetchStatsAndUsers();
    });
    return () => cancelAnimationFrame(id);
  }, [fetchStatsAndUsers]);

  useEffect(() => {
    const id = requestAnimationFrame(() => {
      void fetchAttendance();
    });
    return () => cancelAnimationFrame(id);
  }, [fetchAttendance]);

  // Intern Management Handlers
  const handleOpenCreateIntern = () => {
    setInternModalMode("create");
    setEditingIntern(null);
    setInternModalOpen(true);
  };

  const handleOpenEditIntern = (intern: AdminInternItem) => {
    setInternModalMode("edit");
    setEditingIntern({
      id: intern.id,
      user_id: intern.user_id,
      name: intern.name,
      email: intern.email,
      university: intern.university,
      major: intern.major,
      phone: intern.phone,
      supervisor_id: intern.supervisor_id,
      start_date: intern.start_date,
      end_date: intern.end_date,
      status: intern.status,
    });
    setInternModalOpen(true);
  };

  const handleOpenInternHistory = (internId: string, filter: string = "ALL") => {
    setSelectedInternId(internId);
    setHistoryInitialFilter(filter);
    setHistoryModalOpen(true);
  };

  const mentorsList = usersList
    .filter((u) => u.role === "mentor")
    .map((m) => ({
      user_id: m.user_id,
      name: m.name,
      email: m.email,
    }));

  const filteredInterns = internsList.filter((i) => {
    const q = internSearch.trim().toLowerCase();
    const matchSearch =
      q === "" ||
      i.name.toLowerCase().includes(q) ||
      i.email.toLowerCase().includes(q) ||
      i.university.toLowerCase().includes(q) ||
      i.major.toLowerCase().includes(q);
    const matchStatus = internStatusFilter === "" || i.status === internStatusFilter;
    return matchSearch && matchStatus;
  });

  // Handler open create modal
  const handleOpenCreate = () => {
    setModalMode("create");
    setEditingItem(null);
    setAttendanceModalOpen(true);
  };

  // Handler open edit modal
  const handleOpenEdit = (item: AttendanceRow) => {
    const isUnrecorded = item.id === "00000000-0000-0000-0000-000000000000";
    setModalMode(isUnrecorded ? "create" : "edit");
    setEditingItem({
      id: item.id,
      user_id: item.user_id,
      user_name: item.user_name,
      user_role: item.user_role,
      category: item.category,
      attendance_date: item.attendance_date,
      check_in: item.check_in,
      check_in_distance: item.check_in_distance,
      check_out: item.check_out,
      check_out_distance: item.check_out_distance,
      status: item.status === "BELUM_HADIR" ? "HADIR" : item.status,
      notes: item.notes,
    });
    setAttendanceModalOpen(true);
  };

  // Handler open detail modal
  const handleOpenDetail = (id: string) => {
    if (id === "00000000-0000-0000-0000-000000000000") {
      alert("Peserta berstatus Alpha / Belum Hadir pada tanggal ini, sehingga belum ada rincian GPS atau foto bukti selfie.");
      return;
    }
    setSelectedAttendanceId(id);
    setDetailModalOpen(true);
  };

  // Handler open delete confirmation modal
  const handleOpenDelete = (item: AttendanceRow) => {
    if (item.id === "00000000-0000-0000-0000-000000000000") {
      alert("Rekor ini adalah status Alpha otomatis (belum ada data absensi di database yang perlu dihapus).");
      return;
    }
    setItemToDelete({
      id: item.id,
      user_name: item.user_name,
      category: item.category,
      attendance_date: item.attendance_date,
      status: item.status,
    });
    setDeleteModalOpen(true);
  };

  const handleRefresh = () => {
    fetchStatsAndUsers();
    fetchAttendance();
  };

  const formatTime = (timeStr?: string) => {
    if (!timeStr) return "-";
    const d = new Date(timeStr);
    return d.toLocaleTimeString("id-ID", {
      hour: "2-digit",
      minute: "2-digit",
      timeZone: "Asia/Makassar",
    }) + " WITA";
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case "HADIR":
        return <span className="px-2 py-0.5 rounded-full text-[11px] font-bold bg-emerald-50 text-emerald-700 border border-emerald-200">Hadir</span>;
      case "TERLAMBAT":
        return <span className="px-2 py-0.5 rounded-full text-[11px] font-bold bg-amber-50 text-amber-700 border border-amber-200">Terlambat</span>;
      case "IZIN":
        return <span className="px-2 py-0.5 rounded-full text-[11px] font-bold bg-indigo-50 text-indigo-700 border border-indigo-200">Izin</span>;
      case "SAKIT":
        return <span className="px-2 py-0.5 rounded-full text-[11px] font-bold bg-purple-50 text-purple-700 border border-purple-200">Sakit</span>;
      case "ALPHA":
        return <span className="px-2 py-0.5 rounded-full text-[11px] font-bold bg-rose-50 text-rose-700 border border-rose-200">Alpha</span>;
      default:
        return <span className="px-2 py-0.5 rounded-full text-[11px] font-bold bg-slate-100 text-slate-700 border border-slate-200">{status}</span>;
    }
  };

  return (
    <div className="space-y-5 pb-16">
      {/* Header Banner */}
      <div className="bg-gradient-to-r from-slate-900 via-indigo-950 to-purple-950 text-white p-5 sm:p-6 rounded-3xl shadow-xl flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div className="flex items-center gap-3.5">
          <div className="w-12 h-12 rounded-2xl bg-white/10 backdrop-blur-md border border-white/20 flex items-center justify-center text-purple-300 shadow-inner">
            <ShieldCheck size={26} />
          </div>
          <div>
            <div className="flex items-center gap-2">
              <h1 className="text-lg sm:text-xl font-extrabold tracking-tight">Dashboard Super Admin</h1>
              <span className="px-2 py-0.5 rounded-md bg-purple-500/20 text-purple-300 text-[10px] font-extrabold border border-purple-400/30 uppercase">
                Akses Penuh
              </span>
            </div>
            <p className="text-xs text-slate-300 mt-0.5">
              Manajemen komprehensif seluruh data kehadiran peserta magang dan mentor BPS Jeneponto
            </p>
          </div>
        </div>

        {/* Action Buttons */}
        <div className="flex items-center gap-2.5 w-full sm:w-auto">
          <button
            onClick={handleRefresh}
            className="p-2.5 rounded-xl bg-white/10 hover:bg-white/20 text-white border border-white/20 text-xs font-semibold flex items-center gap-1.5 transition-all active:scale-95 shadow-xs"
            title="Refresh Data"
          >
            <RefreshCw size={14} className={loading ? "animate-spin" : ""} />
            <span className="hidden sm:inline">Refresh</span>
          </button>

          <button
            onClick={activeTab === "interns" ? handleOpenCreateIntern : handleOpenCreate}
            className="flex-1 sm:flex-none px-4 py-2.5 rounded-xl bg-purple-600 hover:bg-purple-500 text-white text-xs font-bold shadow-md hover:shadow-purple-500/25 active:scale-95 transition-all flex items-center justify-center gap-2"
          >
            {activeTab === "interns" ? <UserPlus size={16} /> : <Plus size={16} />}
            <span>{activeTab === "interns" ? "Tambah Peserta Magang" : "Tambah Data Absensi"}</span>
          </button>
        </div>
      </div>

      {/* Section Switcher Tabs */}
      <div className="flex items-center gap-1.5 bg-white border border-slate-200/90 p-1.5 rounded-2xl shadow-2xs w-full sm:w-fit">
        <button
          type="button"
          onClick={() => setActiveTab("attendance")}
          className={`flex-1 sm:flex-none px-4 py-2 rounded-xl text-xs font-bold flex items-center justify-center gap-2 transition-all ${
            activeTab === "attendance"
              ? "bg-slate-900 text-white shadow-xs"
              : "text-slate-600 hover:text-slate-900 hover:bg-slate-100"
          }`}
        >
          <Layers size={14} />
          <span>Data Presensi</span>
        </button>
        <button
          type="button"
          onClick={() => setActiveTab("interns")}
          className={`flex-1 sm:flex-none px-4 py-2 rounded-xl text-xs font-bold flex items-center justify-center gap-2 transition-all ${
            activeTab === "interns"
              ? "bg-purple-700 text-white shadow-xs"
              : "text-slate-600 hover:text-slate-900 hover:bg-slate-100"
          }`}
        >
          <Users size={14} />
          <span>Kelola Peserta Magang</span>
          <span
            className={`px-1.5 py-0.5 rounded-md text-[10px] font-extrabold ${
              activeTab === "interns"
                ? "bg-white/20 text-white"
                : "bg-slate-100 text-slate-600"
            }`}
          >
            {internsList.length}
          </span>
        </button>
      </div>

      {/* KPI Stats Grid */}
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
        {/* Total Absensi */}
        <div className="bg-white border border-slate-200/90 rounded-2xl p-3.5 shadow-2xs">
          <div className="flex items-center justify-between text-slate-500 mb-1">
            <span className="text-[11px] font-semibold">Total Absensi</span>
            <Layers size={13} className="text-slate-400" />
          </div>
          <div className="text-xl font-extrabold text-slate-900">{stats?.total_attendance ?? 0}</div>
          <div className="text-[10px] text-slate-400 font-medium">Rekor Terdata</div>
        </div>

        {/* Hadir */}
        <div className="bg-white border border-slate-200/90 rounded-2xl p-3.5 shadow-2xs">
          <div className="flex items-center justify-between text-emerald-700 mb-1">
            <span className="text-[11px] font-semibold">Hadir</span>
            <CheckCircle2 size={13} className="text-emerald-600" />
          </div>
          <div className="text-xl font-extrabold text-emerald-600">{stats?.total_hadir ?? 0}</div>
          <div className="text-[10px] text-emerald-600/70 font-medium">Tepat Waktu</div>
        </div>

        {/* Terlambat */}
        <div className="bg-white border border-slate-200/90 rounded-2xl p-3.5 shadow-2xs">
          <div className="flex items-center justify-between text-amber-700 mb-1">
            <span className="text-[11px] font-semibold">Terlambat</span>
            <Clock size={13} className="text-amber-600" />
          </div>
          <div className="text-xl font-extrabold text-amber-600">{stats?.total_terlambat ?? 0}</div>
          <div className="text-[10px] text-amber-600/70 font-medium">&gt; 07:30 WITA</div>
        </div>

        {/* Izin */}
        <div className="bg-white border border-slate-200/90 rounded-2xl p-3.5 shadow-2xs">
          <div className="flex items-center justify-between text-indigo-700 mb-1">
            <span className="text-[11px] font-semibold">Izin</span>
            <Calendar size={13} className="text-indigo-600" />
          </div>
          <div className="text-xl font-extrabold text-indigo-600">{stats?.total_izin ?? 0}</div>
          <div className="text-[10px] text-indigo-600/70 font-medium">Tercatat</div>
        </div>

        {/* Sakit */}
        <div className="bg-white border border-slate-200/90 rounded-2xl p-3.5 shadow-2xs">
          <div className="flex items-center justify-between text-purple-700 mb-1">
            <span className="text-[11px] font-semibold">Sakit</span>
            <Award size={13} className="text-purple-600" />
          </div>
          <div className="text-xl font-extrabold text-purple-600">{stats?.total_sakit ?? 0}</div>
          <div className="text-[10px] text-purple-600/70 font-medium">Surat Dokter</div>
        </div>

        {/* Alpha */}
        <div className="bg-white border border-slate-200/90 rounded-2xl p-3.5 shadow-2xs">
          <div className="flex items-center justify-between text-rose-700 mb-1">
            <span className="text-[11px] font-semibold">Tidak Hadir</span>
            <AlertCircle size={13} className="text-rose-600" />
          </div>
          <div className="text-xl font-extrabold text-rose-600">{stats?.total_alpha ?? 0}</div>
          <div className="text-[10px] text-rose-600/70 font-medium">Alpha / Tanpa Ket.</div>
        </div>
      </div>

      {/* Secondary Overview Strip: User Counts & Discipline Rate */}
      <div className="bg-white border border-slate-200/80 rounded-2xl p-3.5 shadow-2xs flex flex-wrap items-center justify-between gap-3 text-xs">
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2 text-slate-700">
            <Users size={14} className="text-indigo-600" />
            <span>Total Pengguna:</span>
            <strong className="text-slate-900 font-bold">
              {(stats?.total_interns ?? 0) + (stats?.total_mentors ?? 0)} Orang
            </strong>
          </div>

          <span className="text-slate-300">|</span>

          <div className="flex items-center gap-2 text-slate-600">
            <span className="px-2 py-0.5 rounded bg-indigo-50 text-indigo-700 font-bold text-[11px]">
              {stats?.total_interns ?? 0} Peserta Magang
            </span>
            <span className="px-2 py-0.5 rounded bg-amber-50 text-amber-700 font-bold text-[11px]">
              {stats?.total_mentors ?? 0} Mentor
            </span>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <span className="text-slate-500">Tingkat Kehadiran Sistem:</span>
          <span className="px-2.5 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 font-extrabold">
            {stats?.attendance_rate ? stats.attendance_rate.toFixed(1) : "0.0"}%
          </span>
        </div>
      </div>

      {activeTab === "attendance" ? (
        <>
          {/* Multi-filter Toolbar */}
          <div className="bg-white border border-slate-200/90 rounded-2xl p-4 shadow-2xs space-y-3.5">
        {/* Row 1: Search & Date & Reset */}
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
          {/* Search Box */}
          <div className="relative sm:col-span-2">
            <Search size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              placeholder="Cari nama peserta / mentor, email, jurusan, catatan..."
              value={searchQuery}
              onChange={(e) => {
                setSearchQuery(e.target.value);
                setPage(1);
              }}
              className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3.5 py-2 text-xs text-slate-900 placeholder-slate-400 focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15 transition-all"
            />
          </div>

          {/* Date Filter */}
          <div className="flex items-center gap-2">
            <input
              type="date"
              value={selectedDate}
              onChange={(e) => {
                setSelectedDate(e.target.value);
                setPage(1);
              }}
              className="w-full bg-slate-50 border border-slate-200 rounded-xl px-3 py-2 text-xs text-slate-800 font-medium focus:outline-none focus:bg-white focus:border-purple-500"
            />
            {selectedDate && (
              <button
                onClick={() => setSelectedDate("")}
                className="px-2.5 py-2 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-600 text-xs font-semibold shrink-0"
                title="Reset Tanggal"
              >
                Semua Tgl
              </button>
            )}
          </div>
        </div>

        {/* Row 2: Category Filter Tabs & Status Filter Buttons */}
        <div className="flex flex-col lg:flex-row items-start lg:items-center justify-between gap-3 pt-2 border-t border-slate-100">
          {/* Category Tabs (Semua, Peserta Magang, Mentor) */}
          <div className="flex items-center gap-1.5 w-full lg:w-auto">
            <span className="text-xs font-bold text-slate-500 mr-1 shrink-0">Kategori:</span>
            <div className="flex items-center p-1 bg-slate-100 rounded-xl">
              <button
                onClick={() => { setSelectedCategory("ALL"); setPage(1); }}
                className={`px-3 py-1.5 rounded-lg text-xs font-bold transition-all ${
                  selectedCategory === "ALL"
                    ? "bg-white text-slate-900 shadow-2xs"
                    : "text-slate-600 hover:text-slate-900"
                }`}
              >
                Semua
              </button>
              <button
                onClick={() => { setSelectedCategory("intern"); setPage(1); }}
                className={`px-3 py-1.5 rounded-lg text-xs font-bold transition-all ${
                  selectedCategory === "intern"
                    ? "bg-white text-indigo-700 shadow-2xs"
                    : "text-slate-600 hover:text-slate-900"
                }`}
              >
                Peserta Magang
              </button>
              <button
                onClick={() => { setSelectedCategory("mentor"); setPage(1); }}
                className={`px-3 py-1.5 rounded-lg text-xs font-bold transition-all ${
                  selectedCategory === "mentor"
                    ? "bg-white text-amber-700 shadow-2xs"
                    : "text-slate-600 hover:text-slate-900"
                }`}
              >
                Mentor
              </button>
            </div>
          </div>

          {/* Status Filter Buttons */}
          <div className="flex flex-wrap items-center gap-1 w-full lg:w-auto">
            <span className="text-xs font-bold text-slate-500 mr-1 shrink-0">Status:</span>
            {[
              { key: "ALL", label: "Semua", activeColor: "bg-slate-900 text-white" },
              { key: "HADIR", label: "Hadir", activeColor: "bg-emerald-600 text-white" },
              { key: "TERLAMBAT", label: "Terlambat", activeColor: "bg-amber-600 text-white" },
              { key: "IZIN", label: "Izin", activeColor: "bg-indigo-600 text-white" },
              { key: "SAKIT", label: "Sakit", activeColor: "bg-purple-600 text-white" },
              { key: "ALPHA", label: "Alpha", activeColor: "bg-rose-600 text-white" },
            ].map((btn) => (
              <button
                key={btn.key}
                onClick={() => { setSelectedStatus(btn.key); setPage(1); }}
                className={`px-2.5 py-1.5 rounded-lg text-xs font-bold transition-all ${
                  selectedStatus === btn.key
                    ? `${btn.activeColor} shadow-2xs`
                    : "bg-slate-100 text-slate-600 hover:text-slate-900 hover:bg-slate-200/80"
                }`}
              >
                {btn.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Main Attendance Table */}
      <div className="bg-white border border-slate-200/90 rounded-2xl overflow-hidden shadow-2xs">
        <div className="p-4 border-b border-slate-100 flex items-center justify-between bg-slate-50/60">
          <div className="text-xs font-bold text-slate-800 flex items-center gap-2">
            <span>Daftar Data Presensi</span>
            <span className="px-2 py-0.5 rounded-full bg-slate-200/80 text-slate-700 text-[10px]">
              {totalRows} Rekor
            </span>
          </div>
        </div>

        {loading ? (
          <div className="py-20 flex flex-col items-center justify-center gap-2.5 text-slate-400">
            <div className="w-7 h-7 rounded-full border-2 border-slate-200 border-t-purple-600 animate-spin" />
            <p className="text-xs font-medium">Memuat data presensi...</p>
          </div>
        ) : attendanceList.length === 0 ? (
          <div className="p-12 text-center text-slate-400 text-xs space-y-2">
            <AlertCircle size={24} className="mx-auto text-slate-300" />
            <p>Tidak ada data absensi yang sesuai dengan filter atau kriteria pencarian.</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs text-slate-700 border-collapse">
              <thead>
                <tr className="bg-slate-50/90 border-b border-slate-200/80 text-[11px] font-bold text-slate-500 uppercase tracking-wider">
                  <th className="py-3 px-4">Pengguna & Kategori</th>
                  <th className="py-3 px-3">Tanggal</th>
                  <th className="py-3 px-3">Jam Masuk</th>
                  <th className="py-3 px-3">Jam Pulang</th>
                  <th className="py-3 px-3">Status</th>
                  <th className="py-3 px-3">Catatan</th>
                  <th className="py-3 px-4 text-center">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {attendanceList.map((item) => (
                  <tr key={`${item.user_id}-${item.attendance_date}-${item.id}`} className="hover:bg-slate-50/80 transition-colors">
                    {/* User Info */}
                    <td className="py-3 px-4">
                      <div className="flex items-center gap-2.5">
                        <div className="w-8 h-8 rounded-xl bg-gradient-to-br from-slate-900 to-indigo-950 text-white font-extrabold text-xs flex items-center justify-center shadow-2xs shrink-0">
                          {item.user_name.charAt(0).toUpperCase()}
                        </div>
                        <div className="min-w-0">
                          <div className="flex items-center gap-1.5">
                            <span className="font-bold text-slate-900 truncate">{item.user_name}</span>
                            <span className={`px-1.5 py-0.2 rounded text-[9px] font-extrabold ${
                              item.user_role === "mentor"
                                ? "bg-amber-100 text-amber-800"
                                : "bg-indigo-100 text-indigo-800"
                            }`}>
                              {item.category}
                            </span>
                          </div>
                          <p className="text-[11px] text-slate-400 truncate">{item.user_email}</p>
                          {item.university && (
                            <p className="text-[10px] text-slate-500 truncate">{item.university}</p>
                          )}
                        </div>
                      </div>
                    </td>

                    {/* Tanggal */}
                    <td className="py-3 px-3 font-semibold text-slate-800 whitespace-nowrap">
                      {item.attendance_date}
                    </td>

                    {/* Jam Masuk */}
                    <td className="py-3 px-3 whitespace-nowrap">
                      <div>
                        <span className="font-bold text-emerald-700">{formatTime(item.check_in)}</span>
                        {item.check_in_distance !== undefined && item.check_in_distance !== null && (
                          <div className="text-[10px] text-slate-400">
                            {item.check_in_distance.toFixed(1)}m dari kantor
                          </div>
                        )}
                      </div>
                    </td>

                    {/* Jam Pulang */}
                    <td className="py-3 px-3 whitespace-nowrap">
                      <div>
                        <span className="font-bold text-indigo-700">{formatTime(item.check_out)}</span>
                        {item.check_out_distance !== undefined && item.check_out_distance !== null && (
                          <div className="text-[10px] text-slate-400">
                            {item.check_out_distance.toFixed(1)}m dari kantor
                          </div>
                        )}
                      </div>
                    </td>

                    {/* Status */}
                    <td className="py-3 px-3 whitespace-nowrap">
                      {getStatusBadge(item.status)}
                    </td>

                    {/* Catatan */}
                    <td className="py-3 px-3 max-w-xs truncate text-[11px] text-slate-600">
                      {item.notes || "-"}
                    </td>

                    {/* Aksi Buttons */}
                    <td className="py-3 px-4 text-center whitespace-nowrap">
                      <div className="flex items-center justify-center gap-1.5">
                        {/* Detail */}
                        <button
                          onClick={() => handleOpenDetail(item.id)}
                          className="p-1.5 rounded-lg bg-slate-100 hover:bg-indigo-50 text-slate-600 hover:text-indigo-600 transition-colors"
                          title="Lihat Detail Presensi"
                        >
                          <Eye size={14} />
                        </button>

                        {/* Edit */}
                        <button
                          onClick={() => handleOpenEdit(item)}
                          className="p-1.5 rounded-lg bg-slate-100 hover:bg-amber-50 text-slate-600 hover:text-amber-600 transition-colors"
                          title="Edit Presensi"
                        >
                          <Edit2 size={14} />
                        </button>

                        {/* Hapus */}
                        <button
                          onClick={() => handleOpenDelete(item)}
                          className="p-1.5 rounded-lg bg-slate-100 hover:bg-rose-50 text-slate-600 hover:text-rose-600 transition-colors"
                          title="Hapus Presensi"
                        >
                          <Trash2 size={14} />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {/* Pagination Controls */}
        {!loading && totalRows > limit && (
          <div className="px-4 py-3 border-t border-slate-100 bg-slate-50/60 flex items-center justify-between text-xs">
            <span className="text-slate-500">
              Halaman <strong className="text-slate-800">{page}</strong> dari{" "}
              <strong className="text-slate-800">{totalPages}</strong> ({totalRows} total rekor)
            </span>
            <div className="flex items-center gap-1.5">
              <button
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                disabled={page <= 1}
                className="px-2.5 py-1.5 rounded-lg bg-white border border-slate-200 text-slate-700 font-semibold hover:bg-slate-100 disabled:opacity-40 disabled:cursor-not-allowed flex items-center gap-1 transition-colors"
              >
                <ChevronLeft size={14} />
                <span>Sebelumnya</span>
              </button>
              <button
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                disabled={page >= totalPages}
                className="px-2.5 py-1.5 rounded-lg bg-white border border-slate-200 text-slate-700 font-semibold hover:bg-slate-100 disabled:opacity-40 disabled:cursor-not-allowed flex items-center gap-1 transition-colors"
              >
                <span>Berikutnya</span>
                <ChevronRight size={14} />
              </button>
            </div>
          </div>
        )}
      </div>
        </>
      ) : (
        /* TAB: KELOLA PESERTA MAGANG */
        <div className="space-y-4">
          {/* Interns Filter & Search Bar */}
          <div className="bg-white border border-slate-200/90 rounded-2xl p-4 shadow-2xs flex flex-col sm:flex-row gap-2.5 items-stretch sm:items-center justify-between">
            <div className="relative flex-1">
              <Search size={14} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
              <input
                type="text"
                placeholder="Cari nama peserta, email, universitas, atau jurusan..."
                value={internSearch}
                onChange={(e) => setInternSearch(e.target.value)}
                className="w-full bg-slate-50 border border-slate-200 rounded-xl pl-9 pr-3.5 py-2 text-xs text-slate-900 placeholder-slate-400 focus:outline-none focus:bg-white focus:border-purple-500 focus:ring-2 focus:ring-purple-500/15 transition-all"
              />
            </div>

            <div className="flex items-center gap-2">
              <select
                value={internStatusFilter}
                onChange={(e) => setInternStatusFilter(e.target.value)}
                className="bg-slate-50 border border-slate-200 rounded-xl px-3 py-2 text-xs text-slate-700 font-semibold focus:outline-none focus:bg-white focus:border-purple-500 cursor-pointer"
              >
                <option value="">Semua Status</option>
                <option value="active">Aktif</option>
                <option value="completed">Selesai Magang</option>
                <option value="inactive">Nonaktif</option>
              </select>

              <button
                type="button"
                onClick={handleOpenCreateIntern}
                className="px-3.5 py-2 rounded-xl bg-purple-600 hover:bg-purple-700 text-white text-xs font-bold flex items-center gap-1.5 shadow-2xs transition-colors shrink-0"
              >
                <UserPlus size={14} />
                <span>Tambah Peserta</span>
              </button>
            </div>
          </div>

          {/* Interns Cards Grid */}
          {loadingInterns ? (
            <div className="py-16 flex flex-col items-center justify-center gap-2.5 text-slate-400">
              <div className="w-6 h-6 rounded-full border-2 border-slate-200 border-t-purple-600 animate-spin" />
              <p className="text-xs font-medium">Memuat data peserta magang...</p>
            </div>
          ) : filteredInterns.length === 0 ? (
            <div className="bg-white border border-slate-200/80 rounded-2xl p-10 text-center text-slate-400 text-xs shadow-2xs space-y-2">
              <Users size={28} className="mx-auto text-slate-300" />
              <p>Tidak ada peserta magang yang sesuai dengan pencarian atau filter.</p>
            </div>
          ) : (
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
              {filteredInterns.map((intern) => {
                const summary = intern.attendance_summary || {
                  hadir: 0,
                  terlambat: 0,
                  izin: 0,
                  sakit: 0,
                  alpha: 0,
                  total_working_days: 0,
                  attendance_rate: 0,
                };

                return (
                  <div
                    key={intern.id}
                    className="bg-white border border-slate-200/90 rounded-2xl p-4 sm:p-5 shadow-2xs hover:border-purple-200 transition-all flex flex-col justify-between gap-4"
                  >
                    <div>
                      <div className="flex items-start justify-between gap-3 mb-3">
                        <div className="flex items-center gap-3 min-w-0">
                          <div className="w-11 h-11 rounded-2xl bg-gradient-to-br from-slate-900 via-slate-800 to-indigo-950 flex items-center justify-center text-white font-extrabold text-sm shrink-0">
                            {intern.name.charAt(0).toUpperCase()}
                          </div>
                          <div className="min-w-0">
                            <h3 className="text-sm font-bold text-slate-900 truncate">{intern.name}</h3>
                            <p className="text-[11px] text-slate-400 flex items-center gap-1 mt-0.5 truncate">
                              <Mail size={11} className="shrink-0" />
                              <span className="truncate">{intern.email}</span>
                            </p>
                          </div>
                        </div>

                        <span
                          className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold capitalize shrink-0 ${
                            intern.status === "active"
                              ? "bg-emerald-50 text-emerald-700 border border-emerald-200"
                              : intern.status === "completed"
                              ? "bg-indigo-50 text-indigo-700 border border-indigo-200"
                              : "bg-slate-100 text-slate-600 border border-slate-200"
                          }`}
                        >
                          {intern.status}
                        </span>
                      </div>

                      <div className="space-y-1.5 pt-3 border-t border-slate-100 text-xs text-slate-600">
                        <div className="flex items-center gap-2">
                          <School size={13} className="text-indigo-600 shrink-0" />
                          <span className="truncate">
                            {intern.university} • <strong className="text-slate-800">{intern.major}</strong>
                          </span>
                        </div>
                        {intern.phone && (
                          <div className="flex items-center gap-2 text-slate-500">
                            <Phone size={13} className="text-slate-400 shrink-0" />
                            <span>{intern.phone}</span>
                          </div>
                        )}
                        <div className="flex items-center gap-2 text-slate-500">
                          <Calendar size={13} className="text-slate-400 shrink-0" />
                          <span>
                            Periode: <strong className="text-slate-800">{intern.start_date} s/d {intern.end_date}</strong>
                          </span>
                        </div>
                        {intern.supervisor_name && (
                          <div className="flex items-center gap-2 text-slate-500">
                            <UserCheck size={13} className="text-indigo-600 shrink-0" />
                            <span>Pembimbing: <strong className="text-slate-700">{intern.supervisor_name}</strong></span>
                          </div>
                        )}
                      </div>
                    </div>

                    {/* Attendance Summary Tiles (Clickable to open InternHistoryModal) */}
                    <div className="bg-slate-50/90 border border-slate-200/80 rounded-2xl p-3.5 space-y-3">
                      <div className="flex items-center justify-between text-xs">
                        <span className="font-bold text-slate-700">
                          Rekap ({summary.total_working_days} Hari Kerja)
                        </span>
                        <span className="px-2 py-0.5 rounded-full bg-indigo-50 border border-indigo-200 text-indigo-700 text-[11px] font-extrabold">
                          {summary.attendance_rate.toFixed(1)}% Hadir
                        </span>
                      </div>

                      <div className="grid grid-cols-5 gap-1.5">
                        {[
                          { label: "Hadir", val: summary.hadir, key: "HADIR", cls: "border-emerald-200 text-emerald-700 bg-white hover:bg-emerald-50" },
                          { label: "Telat", val: summary.terlambat, key: "TERLAMBAT", cls: "border-amber-200 text-amber-700 bg-white hover:bg-amber-50" },
                          { label: "Izin", val: summary.izin, key: "IZIN", cls: "border-indigo-200 text-indigo-700 bg-white hover:bg-indigo-50" },
                          { label: "Sakit", val: summary.sakit || 0, key: "SAKIT", cls: "border-purple-200 text-purple-700 bg-white hover:bg-purple-50" },
                          { label: "Alpha", val: summary.alpha, key: "ALPHA", cls: "border-rose-200 text-rose-700 bg-white hover:bg-rose-50" },
                        ].map((tile) => (
                          <button
                            key={tile.key}
                            type="button"
                            onClick={() => handleOpenInternHistory(intern.id, tile.key)}
                            className={`rounded-xl border py-1.5 px-1 text-center transition-colors ${tile.cls}`}
                            title={`Kelola riwayat ${tile.label}`}
                          >
                            <div className="text-[10px] font-medium">{tile.label}</div>
                            <div className="text-sm font-bold">{tile.val}</div>
                          </button>
                        ))}
                      </div>

                      <div className="flex items-center justify-end gap-2 pt-1">
                        <button
                          type="button"
                          onClick={() => handleOpenEditIntern(intern)}
                          className="px-3 py-1.5 rounded-xl bg-white hover:bg-purple-50 border border-slate-200 hover:border-purple-200 text-slate-700 hover:text-purple-700 text-[11px] font-bold flex items-center gap-1.5 transition-colors"
                        >
                          <Edit2 size={12} />
                          <span>Edit Profil</span>
                        </button>
                        <button
                          type="button"
                          onClick={() => handleOpenInternHistory(intern.id, "ALL")}
                          className="px-3 py-1.5 rounded-xl bg-slate-900 hover:bg-purple-700 text-white text-[11px] font-bold flex items-center gap-1.5 transition-colors shadow-2xs"
                        >
                          <History size={12} />
                          <span>Kelola Presensi</span>
                        </button>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      )}

      {/* Modals */}
      <AdminAttendanceModal
        isOpen={attendanceModalOpen}
        mode={modalMode}
        attendanceData={editingItem}
        usersList={usersList}
        onClose={() => setAttendanceModalOpen(false)}
        onSuccess={handleRefresh}
      />

      <AdminDetailModal
        isOpen={detailModalOpen}
        attendanceId={selectedAttendanceId}
        onClose={() => setDetailModalOpen(false)}
      />

      <AdminDeleteConfirmModal
        isOpen={deleteModalOpen}
        item={itemToDelete}
        onClose={() => setDeleteModalOpen(false)}
        onSuccess={handleRefresh}
      />

      <AdminInternModal
        isOpen={internModalOpen}
        mode={internModalMode}
        internData={editingIntern}
        mentorsList={mentorsList}
        onClose={() => setInternModalOpen(false)}
        onSuccess={handleRefresh}
      />

      <InternHistoryModal
        isOpen={historyModalOpen}
        internId={selectedInternId}
        onClose={() => setHistoryModalOpen(false)}
        initialFilter={historyInitialFilter}
        onDataChange={handleRefresh}
      />
    </div>
  );
}
