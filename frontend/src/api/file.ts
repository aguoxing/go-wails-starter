import request from '@/config/axios'

// File API
export const FileApi = {
  // 查询File分页
  getFilePage: async (params: any) => {
    return await request.get({ url: `/infra/file/page`, params })
  },
  mergeChunk: async (data: any) => {
    return await request.post({ url: '/infra/file/merge', data })
  }
}
