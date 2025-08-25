CREATE TABLE "DTM_Gaji" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "kontrak_sd" date,
  "gaji_gross" decimal,
  "gaji_net" decimal,
  "gaji_13" decimal,
  "thr" decimal,
  "honor_proyek" varchar,
  "penjelasan" varchar,
  "bpjs_tk_kryw" decimal,
  "bpjs_kes_kryw" decimal,
  "pph_21" decimal,
  "lembur_drHR" decimal,
  "periode" date,
  "created_at" timestamp
);

CREATE TABLE "DTM_Kontrak_Talent" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "nik" varchar,
  "status_nikah" varchar,
  "no_kontrak" varchar,
  "tgl_start" date,
  "tgl_stop" date,
  "jenis_kontrak" varchar,
  "tgl_input" date,
  "created_at" timestamp
);

CREATE TABLE "DTM_Rekruitasi" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "nik" varchar,
  "role" varchar,
  "platform_rekrutasi" varchar,
  "nilai_tpa" int,
  "nilai_test_kompetensi" int,
  "nilai_live_coding" int,
  "nilai_wawancara" int,
  "ketik_cepat" int,
  "skck" varchar,
  "cek_sosmed" varchar,
  "nilai_du" int,
  "status_lulus" varchar,
  "link_cv" varchar,
  "catatan" text,
  "created_at" timestamp
);

CREATE TABLE "HRFIN_BPJS" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "bpjs_tk_total" decimal,
  "bpjs_kes_total" decimal,
  "bulan" date,
  "created_at" timestamp
);

CREATE TABLE "DTM_Log_book" (
  "id" SERIAL PRIMARY KEY,
  "nama_talent" varchar,
  "nip" int,
  "role" varchar,
  "nama_singkatan_proyek" varchar,
  "client" varchar,
  "hk_cuti" int,
  "hk_sakit" int,
  "hk_workshop" int,
  "jml_hk_masuk" int,
  "pic" varchar,
  "max_hk" int,
  "deskripsi_total_lembur" varchar,
  "total_lembur_jam" float,
  "total_lembur_jam_acc" float,
  "sisa_logbook_hk" varchar,
  "point_logbook" int,
  "tgl_penyerahan_laporan" varchar,
  "total_point_logbook" int,
  "tgl_wa_du" date,
  "point_wa_du" int,
  "tgl_modul" date,
  "judul_modul" varchar,
  "jml_slide" int,
  "point_modul" int,
  "total_point_prestasi" int,
  "wawancara_orang" int,
  "training_jam" int,
  "wawancara" int,
  "penilaian" int,
  "keterangan" text,
  "bulan" date,
  "created_at" timestamp
);

CREATE TABLE "DTM_Lembur_Pres" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "no_rekening" varchar,
  "total" decimal,
  "bank" varchar,
  "keterangan" varchar,
  "status" varchar,
  "tgl_trf" date,
  "bulan" date,
  "created_at" timestamp
);

CREATE TABLE "HRFIN_Rekening" (
  "id" SERIAL PRIMARY KEY,
  "nama_talent" varchar,
  "nip" int,
  "no_rekening" varchar,
  "bank" varchar,
  "created_at" timestamp
);

CREATE TABLE "DTM_Mapping" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "role" varchar,
  "tim" varchar,
  "divisi_client" varchar,
  "bulan" date,
  "nama_singkatan_proyek" varchar,
  "created_at" timestamp
);

CREATE TABLE "SVI_Project_Monitoring" (
  "id" SERIAL PRIMARY KEY,
  "tgl_spk" date,
  "no_spk" varchar UNIQUE,
  "nama_pekerjaan" varchar,
  "link" text,
  "nama_doc" varchar,
  "nama_singkatan_proyek" varchar UNIQUE,
  "divisi_client" varchar,
  "pm_svi" varchar,
  "pic_client" varchar,
  "tgl_start" date,
  "tgl_stop" date,
  "durasi_ke_skrg" int,
  "jml_bln_proyek" int,
  "harga_dg_ppn" decimal,
  "harga_tnp_ppn" decimal,
  "jumlah_tim" int,
  "rate_plan" decimal,
  "kategori_plan" varchar,
  "rate_actual" decimal,
  "kategori_actual" varchar,
  "tim" varchar,
  "status_project" varchar,
  "jml_termin" int,
  "termin_terbayar" int,
  "sisa_termin_blm_terbayar" int,
  "status_termin_terakhir" varchar,
  "no_add_proyek" varchar,
  "termin_add" int,
  "hasil_survey_kepuasan_pelanggan" varchar,
  "link_survey_kepuasan_pelanggan" text,
  "created_at" timestamp
);

CREATE TABLE "SVI_Daftar_Karyawan" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" varchar UNIQUE,
  "nik" varchar,
  "tgl_lahir" date,
  "alamat_ktp" text,
  "alamat_tempat_tinggal" text,
  "status_pernikahan" varchar,
  "agama" varchar,
  "jenjang_pendidikan" varchar,
  "jurusan" varchar,
  "universitas" varchar,
  "role" varchar,
  "status_karyawan" varchar,
  "created_at" timestamp
);

CREATE TABLE "DTM_Kompetensi" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "role" varchar,
  "level_role" varchar,
  "skill" varchar,
  "level_skill" varchar,
  "tool" varchar,
  "level_tool" varchar,
  "link_evidence" varchar,
  "tgl_update" date,
  "created_at" timestamp
);

CREATE TABLE "PMO_Tagihan_Project" (
  "id" SERIAL PRIMARY KEY,
  "no_spk" varchar,
  "nama_pekerjaan" varchar,
  "singkatan" varchar,
  "client" varchar,
  "tgl_start" date,
  "tgl_stop" date,
  "harga_dg_ppn" decimal,
  "harga_tnp_ppn" decimal,
  "no_termin" varchar,
  "jml_tagihan" int,
  "tgl_tagihan" date,
  "tgl_masuk" date,
  "status" varchar,
  "penjelasan" varchar,
  "sisa_termin_blm_tertagih" varchar,
  "created_at" timestamp
);

CREATE TABLE "PRCM_Deliverable" (
  "id" SERIAL PRIMARY KEY,
  "no_spk" varchar,
  "nama_pekerjaan" varchar,
  "singkatan" varchar,
  "divisi_client" varchar,
  "tgl_start" date,
  "tgl_stop" date,
  "nama_pm" varchar,
  "nama_tim" varchar,
  "deliverable_link" varchar,
  "available_at_svbox" varchar,
  "available_at_drc" varchar,
  "available_at_kms" boolean,
  "available_at_apps" boolean,
  "status_proyek" varchar,
  "created_at" timestamp
);

CREATE TABLE "PMO_Tagihan_Talent" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "role_di_client" varchar,
  "role" varchar,
  "tim" varchar,
  "divisi_client" varchar,
  "pic_client" varchar,
  "singkatan_proyek" varchar,
  "jml_tagihan_mandays_plan" decimal,
  "jml_tagihan_mandays_actual" decimal,
  "termin" varchar,
  "tgl_start_termin" date,
  "tgl_stop_termin" date,
  "bulan_tagihan" date,
  "status1" date,
  "status2" date,
  "penjelasan" text,
  "created_at" timestamp
);

CREATE TABLE "SVI_Manajemen_Mutu" (
  "id" SERIAL PRIMARY KEY,
  "divisi" varchar,
  "mutu" varchar,
  "target" varchar,
  "satuan" varchar,
  "capaian_bulanan" varchar,
  "bulan" date,
  "agregasi_capaian_tahunan" varchar,
  "tahun" int,
  "pass_mutu" boolean,
  "link_evidence" varchar,
  "deskripsi" varchar,
  "created_at" timestamp
);

CREATE TABLE "DTM_Role_Skill_Tools" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" int,
  "role" varchar,
  "level_role" varchar,
  "skillset" varchar,
  "level_skill" varchar,
  "tool" varchar,
  "level_tool" varchar,
  "tgl_update" date,
  "created_at" timestamp
);

CREATE TABLE "SVI_Sales" (
  "id" SERIAL PRIMARY KEY,
  "nama_proyek" varchar,
  "jenis_proyek" varchar,
  "div_client" varchar,
  "divisi_sales" varchar,
  "hasil_feasibility_proyek" text,
  "link_pro_tek_n_dok_non_tek" text,
  "pic_awal_sales" varchar,
  "pemetaan_tim" varchar,
  "tgl_submit_proposal" date,
  "status" varchar,
  "created_at" timestamp
);

CREATE TABLE "SVI_BAST" (
  "id" SERIAL PRIMARY KEY,
  "nama_proyek" varchar,
  "link_delivery_proyek" varchar,
  "start_date_proyek" date,
  "end_date_proyek" date,
  "project_manager" varchar,
  "tanggal_bast" date,
  "link_bast" varchar,
  "tanggal_bak" date,
  "link_bak" varchar,
  "tanggal_bap" date,
  "link_bap" varchar,
  "status" varchar,
  "created_at" timestamp
);

CREATE TABLE "SVMO_Event" (
  "id" SERIAL PRIMARY KEY,
  "jenis_event" varchar,
  "inisiator" varchar,
  "tema" varchar,
  "judul_event" varchar,
  "speaker" text,
  "status_pembuatan_flyer" varchar,
  "jml_penyusunan_sesi" int,
  "penyebaran_marketing" varchar,
  "identifikasi_materi" varchar,
  "tgl_acara_start" date,
  "tgl_acara_stop" date,
  "status" varchar,
  "link_kepuasan_peserta" text,
  "created_at" timestamp
);

CREATE TABLE "SVMO_Check_Ops" (
  "id" SERIAL PRIMARY KEY,
  "judul_event" varchar,
  "jenis_event" varchar,
  "tgl_acara_start" timestamp,
  "tgl_acara_stop" timestamp,
  "keterangan" varchar,
  "persiapan_peserta1_pic" varchar,
  "persiapan_peserta1_checklist" boolean,
  "persiapan_peserta1_keterangan" varchar,
  "persiapan_peserta2_pic" varchar,
  "persiapan_peserta2_checklist" boolean,
  "persiapan_peserta2_keterangan" varchar,
  "persiapan_materi_pic" varchar,
  "persiapan_materi_checklist" Boolean,
  "persiapan_materi_keterangan" varchar,
  "persiapan_materi_h234_pic" varchar,
  "persiapan_materi_h234_checklist" boolean,
  "persiapan_materi_h234_keterangan" varchar,
  "persiapan_link_materi_pembahasan_pic" varchar,
  "persiapan_link_materi_pembahasan_checklist" boolean,
  "persiapan_link_materi_pembahasan_keterangan" varchar,
  "aktivitas_pemaparan_materi_link_zoom_pic" varchar,
  "aktivitas_pemaparan_materi_link_zoom_checklist" boolean,
  "aktivitas_pemaparan_materi_link_zoom_keterangan" varchar,
  "aktivitas_pemaparan_materi_cv_narasumber_pic" varchar,
  "aktivitas_pemaparan_materi_cv_narasumber_checklist" boolean,
  "aktivitas_pemaparan_materi_cv_narasumber_keterangan" varchar,
  "aktivitas_pemaparan_materi_jadwal_acara_pic" varchar,
  "aktivitas_pemaparan_materi_jadwal_acara_checklist" boolean,
  "aktivitas_pemaparan_materi_jadwal_acara_keterangan" varchar,
  "aktivitas_pemaparan_materi_absensi_pic" varchar,
  "aktivitas_pemaparan_materi_absensi_checklist" boolean,
  "aktivitas_pemaparan_materi_absensi_keterangan" varchar,
  "aktivitas_pemaparan_materi_background_pembicara_pic" varchar,
  "aktivitas_pemaparan_materi_background_pembicara_checklist" boolean,
  "aktivitas_pemaparan_materi_background_pembicara_keterangan" varchar,
  "aktivitas_pemaparan_materi_materi_pic" varchar,
  "aktivitas_pemaparan_materi_materi_checklist" boolean,
  "aktivitas_pemaparan_materi_materi_keterangan" varchar,
  "aktivitas_pemaparan_materi_moderator_pic" varchar,
  "aktivitas_pemaparan_materi_moderator_checklist" boolean,
  "aktivitas_pemaparan_materi_moderator_keterangan" varchar,
  "aktivitas_ujian_form_soal_test_pic" varchar,
  "aktivitas_ujian_form_soal_test_checklist" boolean,
  "aktivitas_ujian_form_soal_test_keterangan" varchar,
  "aktivitas_penilaian_acara_form_pic" varchar,
  "aktivitas_penilaian_acara_form_checklist" boolean,
  "aktivitas_penilaian_acara_form_keterangan" varchar,
  "administrasi_surat_penugasan_pic" varchar,
  "administrasi_surat_penugasan_checklist" boolean,
  "administrasi_surat_penugasan_keterangan" varchar,
  "administrasi_cara_penagihan_pic" varchar,
  "administrasi_cara_penagihan_checklist" boolean,
  "administrasi_cara_penagihan_keterangan" varchar,
  "administrasi_surat_pernyataan_pic" varchar,
  "administrasi_surat_pernyataan_checklist" boolean,
  "administrasi_surat_pernyataan_keterangan" varchar,
  "administrasi_materi_print_pic" varchar,
  "administrasi_materi_print_checklist" boolean,
  "administrasi_materi_print_keterangan" varchar,
  "report_penyusunan_pic" varchar,
  "report_penyusunan_checklist" boolean,
  "report_penyusunan_keterangan" varchar,
  "report_pengumpulan_tugas_pic" varchar,
  "report_pengumpulan_tugas_checklist" boolean,
  "report_pengumpulan_tugas_keterangan" varchar,
  "report_absensi_pic" varchar,
  "report_absensi_checklist" boolean,
  "report_absensi_keterangan" varchar,
  "status" varchar,
  "created_at" timestamp
);

CREATE TABLE "HRFIN_Aset_di_Talent" (
  "id" SERIAL PRIMARY KEY,
  "nama" varchar,
  "nip" varchar,
  "nama_aset" varchar,
  "spesifikasi" text,
  "tgl_pembelian" date,
  "status_kondisi_aset" varchar,
  "tgl_penyerahan_ke_talent" date,
  "tgl_pengembalian_ke_sv" date,
  "staf_penerima" varchar,
  "lokasi_aset" varchar,
  "link_bast" text,
  "created_at" timestamp
);

CREATE TABLE "SVMO_Daftar_Peserta" (
  "id" SERIAL PRIMARY KEY,
  "bp_ibu" varchar,
  "nama" varchar,
  "email" varchar,
  "hp_peserta" varchar,
  "institusi" varchar,
  "jabatan" varchar,
  "alamat" text,
  "contact_person" varchar,
  "contact_person_email" varchar,
  "contact_person_telp" varchar,
  "contact_person_hp" varchar,
  "status_pembayaran" varchar,
  "schedule_hotel" varchar,
  "status_invoice" varchar,
  "nama_event" varchar,
  "tgl_event_start" date,
  "keterangan" text,
  "created_at" timestamp
);

CREATE TABLE "SVI_Risk_Reg" (
  "id" SERIAL,
  "risk_id" SERIAL,
  "kategori" varchar,
  "rangkuman" varchar,
  "lokasi" varchar,
  "pemilik" varchar,
  "kontrol_eksisting" text,
  "likelihood" int,
  "dampak" int,
  "skor_awal" int,
  "tingkat_awal" varchar,
  "pilihan_penanganan" varchar,
  "kontrol_diusulkan" text,
  "likelihood_pasca" int,
  "dampak_pasca" int,
  "skor_pasca" int,
  "tingkat_pasca" varchar,
  "keterangan" text,
  "referensi" text,
  "created_at" timestamp,
  PRIMARY KEY ("id", "risk_id")
);

CREATE TABLE "menu_types" (
  "menu_type_id" SERIAL UNIQUE PRIMARY KEY,
  "menu_type_name" varchar
);

INSERT INTO sim.menu_types (menu_type_name) VALUES
	 ('DTM'),
	 ('HRFIN'),
	 ('PMO'),
	 ('PRCM'),
	 ('SVI'),
	 ('SVMO');

CREATE TABLE "menus" (
  "menu_id" SERIAL UNIQUE PRIMARY KEY,
  "menu_type_id" int,
  "menu_name" varchar,
  "menu_has_sub" boolean,
  "menu_url" varchar,
  "menu_is_active" boolean
);

INSERT INTO sim.menus (menu_type_id,menu_name,menu_has_sub,menu_url,menu_is_active) VALUES
	 (1,'DTM',true,'dtm',true),
	 (2,'HRFIN',true,'hrfin',true),
	 (3,'PMO',true,'pmo',true),
	 (4,'PRCM',true,'prcm',true),
	 (5,'SVI',true,'svi',true),
	 (6,'SVMO',true,'svmo',true);

CREATE TABLE "sub_menus" (
  "sub_menu_id" SERIAL UNIQUE PRIMARY KEY,
  "menu_id" int,
  "sub_menu_name" varchar,
  "sub_menu_url" varchar,
  "sub_menu_is_active" boolean
);

INSERT INTO sim.sub_menus (menu_id,sub_menu_name,sub_menu_url,sub_menu_is_active) VALUES
	 (1,'Gaji','gaji',true),
	 (1,'Kompetensi','kompetensi',true),
	 (1,'Kontrak Talent','kontraktalent',true),
	 (1,'Lembur Pres','lemburpres',true),
	 (1,'Logbook','logbook',true),
	 (1,'Mapping','mapping',true),
	 (1,'Rekruitasi','rekruitasi',true),
	 (1,'Role Skill Tools','roleskilltools',true),
	 (2,'Aset di Talent','asetditalent',true),
	 (2,'BPJS','bpjs',true),
	 (2,'Rekening','rekening',true),
	 (3,'Tagihan Project','tagihanproject',true),
	 (3,'Tagihan Talent','tagihantalent',true),
	 (4,'Deliverable','deliverable',true),
	 (5,'BAST','bast',true),
	 (5,'Daftar Karyawan','daftarkaryawan',true),
	 (5,'Manajemen Mutu','manajemenmutu',true),
	 (5,'Project Monitoring','projectmonitoring',true),
	 (5,'Risk Register','riskregister',true),
	 (5,'Sales','sales',true),
	 (6,'Check Ops','checkops',true),
	 (6,'Daftar Peserta','daftarpeserta',true),
	 (6,'Event','event',true);
