import request from '@/utils/request'

export interface ContractReviewPayload {
  reviewNo: string
  reviewStatus: string
  reviewDate: string
  createdBy: string
  createdDept: string
  sourceType: string
  purchaseOrderNo: string
  customerName: string
  customerContact: string
  customerPhone: string
  customerOrderDate: string
  remark: string
  processCode: string
  quantity: number
  unit: string
  customerMaterialNo: string
  productId: number
  productCode: string
  productName: string
  productSpec: string
  productDesc: string
  packageRequirement: string
  productionConclusion: string
  productionConfirmUser: string
  productionConfirmTime: string
  productionComment: string
  capacitySatisfied: string
  deliverySatisfied: string
  materialReadyStatus: string
  productionRiskLevel: string
  productionRiskDesc: string
  receiveDate: string
  signBackDate: string
  stockStatus: string
  repurchaseDate: string
  techConclusion: string
  techRequirement: string
  techConfirmUser: string
  techConfirmDate: string
  techConfirmTime: string
  techComment: string
  processMature: string
  needSample: boolean
  needSpecialEquipment: boolean
  techRiskLevel: string
  techRiskDesc: string
  qualityConclusion: string
  qualityConfirmUser: string
  qualityConfirmDate: string
  qualityConfirmTime: string
  qualityComment: string
  inspectionStandard: string
  needInspectionReport: boolean
  qualityRiskLevel: string
  qualityRiskDesc: string
  approvalStatus: string
  approvalUser: string
  approvalTime: string
  approvalComment: string
  rejectReason: string
  isApproved: boolean
  issueStatus: string
  isIssued: boolean
  issuedBy: string
  issuedTime: string
  issueRemark: string
  productionOrderNo: string
  qualityRequirement: string
  orderQuantity: number
  price: number
  deliveryDate: string
  attachments: string
  operationLogs: string
}

export interface ContractReviewListParams {
  purchaseOrderNo?: string
  customerName?: string
  isIssued?: string
  isApproved?: string
  reviewStatus?: string
  approvalStatus?: string
  issueStatus?: string
}

export interface ContractReviewApprovalPayload {
  approvalStatus: string
  approvalUser: string
  approvalComment: string
  rejectReason: string
}

export interface ContractReviewIssuePayload {
  isIssued: boolean
  productionOrderNo?: string
  issuedBy?: string
  issueRemark?: string
}

export function contractReviewList(params: ContractReviewListParams) {
  return request({
    url: '/api/contract_review',
    method: 'get',
    params
  })
}

export function contractReviewDetail(id: number) {
  return request({
    url: `/api/contract_review/${id}`,
    method: 'get'
  })
}

export function contractReviewCreate(data: ContractReviewPayload) {
  return request({
    url: '/api/contract_review',
    method: 'post',
    data
  })
}

export function contractReviewUpdate(id: number, data: ContractReviewPayload) {
  return request({
    url: `/api/contract_review/${id}`,
    method: 'put',
    data
  })
}

export function contractReviewDelete(id: number) {
  return request({
    url: `/api/contract_review/${id}`,
    method: 'delete'
  })
}

export function contractReviewApprove(id: number, data: ContractReviewApprovalPayload) {
  return request({
    url: `/api/contract_review/${id}/approve`,
    method: 'patch',
    data
  })
}

export function contractReviewIssue(id: number, data: ContractReviewIssuePayload) {
  return request({
    url: `/api/contract_review/${id}/issue`,
    method: 'patch',
    data
  })
}
