source_filename = "blood"
target datalayout = "e-m:e-i8:8:32-i16:16:32-i64:64-i128:128-n32:64-S128"
target triple = "aarch64-unknown-linux-gnu"
!0 = !{!"branch_weights", i32 1, i32 10000}
!1 = !{!"branch_weights", i32 10000, i32 1}
%S_248d5a6a380bcbebd570bf109b32be90 = type { i64 }
%S_261dbd66b5d3176e4c59a219db461741 = type { { ptr, i64, i64 } }
%S_2854950e9fe14ba0fe99b7205396c25a = type { { ptr, i64, i64 } }
%S_bb232552104119ac37f5442112fb6c0a = type { { ptr, i64, i64 } }
@.fn_426aa4ff6c13dcec0e2366cad3edc401 = external hidden constant i8
@.fn_5a6eef2af6c35493692f427a87ef798d = external hidden constant i8
@.fn_7cecfbbaa66674846c6df26cf729da2e = external hidden constant i8
@.fn_7dc8bc0a3f4b12831ac65bfe1a766563 = external hidden constant i8
@.fn_99e7a00b618964dc15e70cffc74b66a5 = external hidden constant i8
$.site_.fn_5a6eef2af6c35493692f427a87ef798d_0 = comdat any
@.site_.fn_5a6eef2af6c35493692f427a87ef798d_0 = linkonce hidden constant { i32, i32 } { i32 trunc (i64 sub (i64 ptrtoint (ptr @.fn_5a6eef2af6c35493692f427a87ef798d to i64), i64 ptrtoint (ptr @.site_.fn_5a6eef2af6c35493692f427a87ef798d_0 to i64)) to i32), i32 0 }, section ".blood_blame", comdat, align 4
@__blood_buf_empty = external hidden global [8 x i8], align 64
declare hidden void @__blood_schedule_drop(ptr nonnull, ptr nonnull) noinline nounwind
declare hidden void @__blood_trap_arena_out_of_memory(ptr) cold noreturn noinline nounwind
declare hidden void @__blood_trap_bounds(ptr, i64, i64) cold noreturn noinline nounwind
declare hidden void @__blood_trap_bounds_check(ptr) cold noreturn noinline nounwind
declare hidden void @__blood_trap_buffer_copy_budget_exceeded(ptr) cold noreturn noinline nounwind
declare hidden void @__blood_trap_heap_budget_exceeded(ptr) cold noreturn noinline nounwind
declare void @_exit(i32) noreturn nounwind nonlazybind
define internal fastcc noundef i1 @blood$gocc_kernels.above$7dc8bc0a3f4b12831ac65bfe1a766563(ptr noalias readonly nocapture align 4 %arg_0_ptr, i64 noundef %arg_0_len, i32 noundef %arg_1) inlinehint align 64 #0 {
entry_alloca:
  %slot_1 = alloca i32, align 4
  %slot_2 = alloca i64, align 8
  %slot_3 = alloca i64, align 8
  %slot_4 = alloca i64, align 8
  %slot_5 = alloca i64, align 8
  %slot_6 = alloca i64, align 8
  %slot_7 = alloca i64, align 8
  %slot_8 = alloca {}, align 1
  %slot_9 = alloca {}, align 1
  %slen_0 = icmp ule i64 %arg_0_len, 9223372036854775807
  call void @llvm.assume(i1 %slen_0)
  store i32 %arg_1, ptr %slot_1, align 4
  br label %bb_0
bb_0:
  store i64 %arg_0_len, ptr %slot_2, align 8
  store i64 0, ptr %slot_3, align 8
  %r_3 = load i64, ptr %slot_3, align 8
  store i64 %r_3, ptr %slot_4, align 8
  br label %bb_1
bb_1:
  %r_4 = load i64, ptr %slot_4, align 8
  %r_5 = load i64, ptr %slot_2, align 8
  %r_6 = icmp ult i64 %r_4, %r_5
  br i1 %r_6, label %bb_2, label %bb_3
bb_2:
  %r_8 = load i64, ptr %slot_4, align 8
  %r_9 = add nuw i64 %r_8, 1
  store i64 %r_9, ptr %slot_5, align 8
  %r_11 = load i64, ptr %slot_4, align 8
  store i64 %r_11, ptr %slot_7, align 8
  %r_20 = load i64, ptr %slot_7, align 8
  store i64 %r_20, ptr %slot_6, align 8
  br label %bb_5
bb_3:
  br label %bb_10
bb_4:
  %r_10 = load i64, ptr %slot_5, align 8
  store i64 %r_10, ptr %slot_4, align 8
  br label %bb_1
bb_5:
  %r_12 = load i64, ptr %slot_6, align 8
  %gep_s_0 = getelementptr inbounds i32, ptr %arg_0_ptr, i64 %r_12
  %r_13 = load i32, ptr %gep_s_0, align 4
  %r_14 = load i32, ptr %slot_1, align 4
  %r_15 = icmp sgt i32 %r_13, %r_14
  br i1 %r_15, label %bb_7, label %bb_8
bb_6:
  br label %bb_9
bb_7:
  ret i1 true
bb_8:
  br label %bb_6
bb_9:
  %r_18 = select i1 true, i8 0, i8 0
  br label %bb_4
bb_10:
  %r_22 = select i1 true, i8 0, i8 0
  ret i1 false
}
define internal fastcc noundef i32 @blood$gocc_kernels.at$5a6eef2af6c35493692f427a87ef798d(ptr noalias readonly nocapture align 4 %arg_0_ptr, i64 noundef %arg_0_len, i64 noundef %arg_1) inlinehint #0 {
entry_alloca:
  %slot_1 = alloca i64, align 8
  %slen_0 = icmp ule i64 %arg_0_len, 9223372036854775807
  call void @llvm.assume(i1 %slen_0)
  store i64 %arg_1, ptr %slot_1, align 8
  br label %bb_0
bb_0:
  %r_0 = load i64, ptr %slot_1, align 8
  %oob_0 = icmp uge i64 %r_0, %arg_0_len
  br i1 %oob_0, label %idx_trap_0, label %idx_ok_0, !prof !0
idx_trap_0:
  call void @__blood_trap_bounds(ptr @.site_.fn_5a6eef2af6c35493692f427a87ef798d_0, i64 %r_0, i64 %arg_0_len) #1
  unreachable
idx_ok_0:
  %gep_s_1 = getelementptr inbounds i32, ptr %arg_0_ptr, i64 %r_0
  %r_1 = load i32, ptr %gep_s_1, align 4
  ret i32 %r_1
}
define internal fastcc i8 @blood$gocc_kernels.fill$7cecfbbaa66674846c6df26cf729da2e(ptr noalias nonnull nocapture align 8 dereferenceable(16) %arg_0, i16 noundef %arg_1) inlinehint align 64 #0 {
entry_alloca:
  %slot_1 = alloca i16, align 2
  %slot_2 = alloca i64, align 8
  %slot_3 = alloca i64, align 8
  %slot_4 = alloca i64, align 8
  %slot_5 = alloca i64, align 8
  %slot_6 = alloca i64, align 8
  %slot_7 = alloca i64, align 8
  %slot_8 = alloca {}, align 1
  store i16 %arg_1, ptr %slot_1, align 2
  br label %bb_0
bb_0:
  %sllp_0 = getelementptr inbounds { ptr, i64 }, ptr %arg_0, i64 0, i32 1
  %r_1 = load i64, ptr %sllp_0, align 8
  store i64 %r_1, ptr %slot_2, align 8
  store i64 0, ptr %slot_3, align 8
  %r_3 = load i64, ptr %slot_3, align 8
  store i64 %r_3, ptr %slot_4, align 8
  br label %bb_1
bb_1:
  %r_4 = load i64, ptr %slot_4, align 8
  %r_5 = load i64, ptr %slot_2, align 8
  %r_6 = icmp ult i64 %r_4, %r_5
  br i1 %r_6, label %bb_2, label %bb_3
bb_2:
  %r_8 = load i64, ptr %slot_4, align 8
  %r_9 = add nuw i64 %r_8, 1
  store i64 %r_9, ptr %slot_5, align 8
  %r_11 = load i64, ptr %slot_4, align 8
  store i64 %r_11, ptr %slot_7, align 8
  %r_16 = load i64, ptr %slot_7, align 8
  store i64 %r_16, ptr %slot_6, align 8
  br label %bb_5
bb_3:
  br label %bb_6
bb_4:
  %r_10 = load i64, ptr %slot_5, align 8
  store i64 %r_10, ptr %slot_4, align 8
  br label %bb_1
bb_5:
  %r_12 = load i16, ptr %slot_1, align 2
  %r_13 = load i64, ptr %slot_6, align 8
  %slp_1 = load ptr, ptr %arg_0, align 8
  %gep_s_1 = getelementptr inbounds i16, ptr %slp_1, i64 %r_13
  store i16 %r_12, ptr %gep_s_1, align 2
  br label %bb_4
bb_6:
  %r_18 = select i1 true, i8 0, i8 0
  ret i8 %r_18
}
define hidden fastcc i8 @blood$gocc_kernels.goccdriver.main$99e7a00b618964dc15e70cffc74b66a5() #0 {
entry_alloca:
  %slot_0 = alloca %S_2854950e9fe14ba0fe99b7205396c25a, align 8
  %slot_1 = alloca i8, align 1
  %slot_2 = alloca %S_261dbd66b5d3176e4c59a219db461741, align 8
  %slot_3 = alloca i32, align 4
  %slot_4 = alloca %S_bb232552104119ac37f5442112fb6c0a, align 8
  %slot_5 = alloca { ptr, i64 }, align 8
  %slot_6 = alloca { ptr, i64, i64 }, align 8
  %slot_7 = alloca { ptr, i64 }, align 8
  %slot_8 = alloca { ptr, i64, i64 }, align 8
  %slot_9 = alloca { ptr, i64 }, align 8
  %slot_10 = alloca { ptr, i64, i64 }, align 8
  %areg_0 = getelementptr inbounds i8, ptr %slot_0, i64 0
  %areg_8 = getelementptr inbounds i8, ptr %slot_2, i64 0
  %areg_16 = getelementptr inbounds i8, ptr %slot_4, i64 0
  %areg_25 = getelementptr inbounds i8, ptr %slot_6, i64 0
  %areg_26 = getelementptr inbounds i8, ptr %slot_6, i64 0
  %areg_27 = getelementptr inbounds i8, ptr %slot_8, i64 0
  %areg_28 = getelementptr inbounds i8, ptr %slot_8, i64 0
  %areg_29 = getelementptr inbounds i8, ptr %slot_10, i64 0
  %areg_30 = getelementptr inbounds i8, ptr %slot_10, i64 0
  br label %bb_0
bb_0:
  store { ptr, i64, i64 } zeroinitializer, ptr %areg_25, align 8
  call void @llvm.memmove.p0.p0.i64(ptr nonnull align 8 %areg_0, ptr nonnull align 8 %areg_26, i64 24, i1 false)
  %areg_2 = getelementptr inbounds i8, ptr %slot_0, i64 0
  %r_3.lp = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_0, i64 0, i32 1
  %r_3 = load i64, ptr %r_3.lp, align 8, !range !{i64 0, i64 281474976710656}
  %areg_4 = getelementptr inbounds i8, ptr %slot_0, i64 0
  %bsl5_h = load ptr, ptr %slot_0, align 8
  %bsl5_lp = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_0, i64 0, i32 1
  %bsl5_l = load i64, ptr %bsl5_lp, align 8, !range !{i64 0, i64 281474976710656}
  %bsl_z_5 = icmp eq i64 %bsl5_l, 0
  %bsl_nz_5 = icmp ne ptr %bsl5_h, null
  %bsl_inv_5 = or i1 %bsl_z_5, %bsl_nz_5
  call void @llvm.assume(i1 %bsl_inv_5)
  br i1 %bsl_z_5, label %bsl_null_5, label %bsl_nn_5
bsl_null_5:
  br label %bsl_done_5
bsl_nn_5:
  call void @llvm.assume(i1 true) [ "separate_storage"(ptr %bsl5_h, ptr %slot_0) ]
  %bslep_5 = getelementptr inbounds i32, ptr %bsl5_h, i64 0
  br label %bsl_done_5
bsl_done_5:
  %bslres_p_5 = phi ptr [ @__blood_buf_empty, %bsl_null_5 ], [ %bslep_5, %bsl_nn_5 ]
  %bslres_l_5 = sub i64 %r_3, 0
  %bslv0_5 = insertvalue { ptr, i64 } poison, ptr %bslres_p_5, 0
  %r_5 = insertvalue { ptr, i64 } %bslv0_5, i64 %bslres_l_5, 1
  store { ptr, i64 } %r_5, ptr %slot_7, align 8
  %csl_6 = load { ptr, i64 }, ptr %slot_7, align 8
  %cslp_6 = extractvalue { ptr, i64 } %csl_6, 0
  %csll_6 = extractvalue { ptr, i64 } %csl_6, 1
  %r_7 = call fastcc i1 @blood$gocc_kernels.above$7dc8bc0a3f4b12831ac65bfe1a766563(ptr %cslp_6, i64 %csll_6, i32 0)
  %bdcp_7 = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_0, i64 0, i32 2
  %bdcap_7 = load i64, ptr %bdcp_7, align 8
  %bdst_7 = icmp eq i64 %bdcap_7, 0
  br i1 %bdst_7, label %bddn_7, label %bdfr_7
bdfr_7:
  %bdp_7 = load ptr, ptr %slot_0, align 8
  %bdpi_7 = ptrtoint ptr %bdp_7 to i64
  call fastcc i8 @blood$std.rt.buf_free_sized$1203f36ed98341213441a5574d6ba7e6(i64 %bdpi_7, i64 %bdcap_7, i64 4) noinline
  br label %bddn_7
bddn_7:
  %bz8_8 = zext i1 %r_7 to i8
  store i8 %bz8_8, ptr %slot_1, align 1
  br label %bb_1
bb_1:
  store { ptr, i64, i64 } zeroinitializer, ptr %areg_27, align 8
  call void @llvm.memmove.p0.p0.i64(ptr nonnull align 8 %areg_8, ptr nonnull align 8 %areg_28, i64 24, i1 false)
  %areg_10 = getelementptr inbounds i8, ptr %slot_2, i64 0
  %r_11.lp = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_2, i64 0, i32 1
  %r_11 = load i64, ptr %r_11.lp, align 8, !range !{i64 0, i64 281474976710656}
  %areg_12 = getelementptr inbounds i8, ptr %slot_2, i64 0
  %bsl14_h = load ptr, ptr %slot_2, align 8
  %bsl14_lp = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_2, i64 0, i32 1
  %bsl14_l = load i64, ptr %bsl14_lp, align 8, !range !{i64 0, i64 281474976710656}
  %bsl_z_14 = icmp eq i64 %bsl14_l, 0
  %bsl_nz_14 = icmp ne ptr %bsl14_h, null
  %bsl_inv_14 = or i1 %bsl_z_14, %bsl_nz_14
  call void @llvm.assume(i1 %bsl_inv_14)
  br i1 %bsl_z_14, label %bsl_null_14, label %bsl_nn_14
bsl_null_14:
  br label %bsl_done_14
bsl_nn_14:
  call void @llvm.assume(i1 true) [ "separate_storage"(ptr %bsl14_h, ptr %slot_2) ]
  %bslep_14 = getelementptr inbounds i32, ptr %bsl14_h, i64 0
  br label %bsl_done_14
bsl_done_14:
  %bslres_p_14 = phi ptr [ @__blood_buf_empty, %bsl_null_14 ], [ %bslep_14, %bsl_nn_14 ]
  %bslres_l_14 = sub i64 %r_11, 0
  %bslv0_14 = insertvalue { ptr, i64 } poison, ptr %bslres_p_14, 0
  %r_13 = insertvalue { ptr, i64 } %bslv0_14, i64 %bslres_l_14, 1
  store { ptr, i64 } %r_13, ptr %slot_9, align 8
  %csl_15 = load { ptr, i64 }, ptr %slot_9, align 8
  %cslp_15 = extractvalue { ptr, i64 } %csl_15, 0
  %csll_15 = extractvalue { ptr, i64 } %csl_15, 1
  %r_15 = call fastcc i32 @blood$gocc_kernels.at$5a6eef2af6c35493692f427a87ef798d(ptr %cslp_15, i64 %csll_15, i64 0)
  %bdcp_16 = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_2, i64 0, i32 2
  %bdcap_16 = load i64, ptr %bdcp_16, align 8
  %bdst_16 = icmp eq i64 %bdcap_16, 0
  br i1 %bdst_16, label %bddn_16, label %bdfr_16
bdfr_16:
  %bdp_16 = load ptr, ptr %slot_2, align 8
  %bdpi_16 = ptrtoint ptr %bdp_16 to i64
  call fastcc i8 @blood$std.rt.buf_free_sized$1203f36ed98341213441a5574d6ba7e6(i64 %bdpi_16, i64 %bdcap_16, i64 4) noinline
  br label %bddn_16
bddn_16:
  store i32 %r_15, ptr %slot_3, align 4
  br label %bb_2
bb_2:
  store { ptr, i64, i64 } zeroinitializer, ptr %areg_29, align 8
  call void @llvm.memmove.p0.p0.i64(ptr nonnull align 8 %areg_16, ptr nonnull align 8 %areg_30, i64 24, i1 false)
  %areg_18 = getelementptr inbounds i8, ptr %slot_4, i64 0
  %r_19.lp = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_4, i64 0, i32 1
  %r_19 = load i64, ptr %r_19.lp, align 8, !range !{i64 0, i64 281474976710656}
  %areg_20 = getelementptr inbounds i8, ptr %slot_4, i64 0
  %bsl22_h = load ptr, ptr %slot_4, align 8
  %bsl22_lp = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_4, i64 0, i32 1
  %bsl22_l = load i64, ptr %bsl22_lp, align 8, !range !{i64 0, i64 281474976710656}
  %bsl_z_22 = icmp eq i64 %bsl22_l, 0
  %bsl_nz_22 = icmp ne ptr %bsl22_h, null
  %bsl_inv_22 = or i1 %bsl_z_22, %bsl_nz_22
  call void @llvm.assume(i1 %bsl_inv_22)
  br i1 %bsl_z_22, label %bsl_null_22, label %bsl_nn_22
bsl_null_22:
  br label %bsl_done_22
bsl_nn_22:
  call void @llvm.assume(i1 true) [ "separate_storage"(ptr %bsl22_h, ptr %slot_4) ]
  %bslep_22 = getelementptr inbounds i16, ptr %bsl22_h, i64 0
  br label %bsl_done_22
bsl_done_22:
  %bslres_p_22 = phi ptr [ @__blood_buf_empty, %bsl_null_22 ], [ %bslep_22, %bsl_nn_22 ]
  %bslres_l_22 = sub i64 %r_19, 0
  %bslv0_22 = insertvalue { ptr, i64 } poison, ptr %bslres_p_22, 0
  %r_21 = insertvalue { ptr, i64 } %bslv0_22, i64 %bslres_l_22, 1
  store { ptr, i64 } %r_21, ptr %slot_5, align 8
  %r_24 = call fastcc i8 @blood$gocc_kernels.fill$7cecfbbaa66674846c6df26cf729da2e(ptr %slot_5, i16 0)
  %bdcp_23 = getelementptr inbounds { ptr, i64, i64 }, ptr %slot_4, i64 0, i32 2
  %bdcap_23 = load i64, ptr %bdcp_23, align 8
  %bdst_23 = icmp eq i64 %bdcap_23, 0
  br i1 %bdst_23, label %bddn_23, label %bdfr_23
bdfr_23:
  %bdp_23 = load ptr, ptr %slot_4, align 8
  %bdpi_23 = ptrtoint ptr %bdp_23 to i64
  call fastcc i8 @blood$std.rt.buf_free_sized$1203f36ed98341213441a5574d6ba7e6(i64 %bdpi_23, i64 %bdcap_23, i64 2) noinline
  br label %bddn_23
bddn_23:
  ret i8 %r_24
}
define hidden fastcc noundef i64 @blood$std.ffi.Ptr.raw_a65c49fc7063f59d49ec6709d34dd3545ad5f3e250d3057d$426aa4ff6c13dcec0e2366cad3edc401(i64 noundef %arg_0) inlinehint nofree nosync memory(argmem: read) willreturn mustprogress #0 {
entry_alloca:
  %slot_0 = alloca %S_248d5a6a380bcbebd570bf109b32be90, align 8
  store i64 %arg_0, ptr %slot_0, align 8
  br label %bb_0
bb_0:
  %r_0 = load i64, ptr %slot_0, align 8
  ret i64 %r_0
}
declare hidden fastcc { i64, i64, i64 } @blood$std.rt.buf_copy_val_aligned$7eece1b599e48ec6b73fc9fc5b2ebe2c(i64 noundef, i64 noundef, i64 noundef, i64 noundef, i64 noundef, i64 noundef) #0
declare hidden fastcc i8 @blood$std.rt.buf_free_sized$1203f36ed98341213441a5574d6ba7e6(i64 noundef, i64 noundef, i64 noundef) #0
declare i32 @dprintf(i32, ptr nocapture readonly, ...) nounwind nonlazybind
declare i32 @dup2(i32, i32) nounwind nonlazybind
declare i32 @fflush(ptr) nounwind nonlazybind
declare void @free(ptr) nounwind nonlazybind
declare void @llvm.assume(i1 noundef)
declare i64 @llvm.ctlz.i64(i64, i1 immarg) nounwind readnone
declare void @llvm.memcpy.p0.p0.i64(ptr noalias nocapture writeonly, ptr noalias nocapture readonly, i64, i1 immarg)
declare void @llvm.memmove.p0.p0.i64(ptr nocapture writeonly, ptr nocapture readonly, i64, i1 immarg)
declare void @llvm.memset.p0.i64(ptr nocapture writeonly, i8, i64, i1 immarg)
declare ptr @llvm.threadlocal.address.p0(ptr nonnull) nounwind readnone
declare i64 @llvm.uadd.sat.i64(i64, i64) nounwind readnone
declare { i64, i1 } @llvm.uadd.with.overflow.i64(i64, i64) nounwind readnone
declare i64 @llvm.umin.i64(i64, i64) nounwind readnone
declare { i64, i1 } @llvm.umul.with.overflow.i64(i64, i64) nounwind readnone
declare noalias ptr @malloc(i64) nounwind nonlazybind
declare i32 @memcmp(ptr nocapture readonly, ptr nocapture readonly, i64) nounwind readonly nonlazybind
declare i32 @posix_memalign(ptr, i64, i64) nounwind nonlazybind
declare i32 @printf(ptr nocapture readonly, ...) nounwind nonlazybind
declare i32 @strcmp(ptr nocapture readonly, ptr nocapture readonly) nounwind readonly nonlazybind
declare double @strtod(ptr, ptr) nounwind nonlazybind
declare i64 @strtoll(ptr, ptr, i32) nounwind nonlazybind
declare i64 @strtoull(ptr, ptr, i32) nounwind nonlazybind
attributes #0 = { nounwind "frame-pointer"="non-leaf" "less-precise-fpmad"="false" "no-infs-fp-math"="false" "no-nans-fp-math"="false" "unsafe-fp-math"="false" "probe-stack"="inline-asm" "stack-probe-size"="4096" "warn-stack-size"="16777216" "target-cpu"="generic" "target-features"="+v8.2a,+dotprod,+lse" }
attributes #1 = { cold noreturn nounwind }
