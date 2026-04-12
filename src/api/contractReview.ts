import request from '@/utils/request'

export interface ContractReviewPayload {
  purchaseOrderNo: string
  customerName: string
  remark: string
  processCode: string
  quantity: number
  customerMaterialNo: string
  productId: number
  productCode: string
  productName: string
  productSpec: string
  productDesc: string
  productionConfirmUser: string
  receiveDate: string
  signBackDate: string
  stockStatus: string
  repurchaseDate: string
  techRequirement: string
  techConfirmUser: string
  techConfirmDate: string
  qualityConfirmUser: string
  qualityConfirmDate: string
  isApproved: boolean
  isIssued: boolean
  productionOrderNo: string
  qualityRequirement: string
  orderQuantity: number
  price: number
  deliveryDate: string
}

export function contractReviewList(params: { purchaseOrderNo?: string; customerName?: string; isIssued?: string; isApproved?: string }) {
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

export function contractReviewIssue(id: number, data: { isIssued: boolean; productionOrderNo?: string }) {
  return request({
    url: `/api/contract_review/${id}/issue`,
    method: 'patch',
    data
  })
}
